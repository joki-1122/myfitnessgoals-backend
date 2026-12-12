package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"myfitnessgoals-api/internal/infrastructure/db"
	"myfitnessgoals-api/internal/infrastructure/objectstorage"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const (
	defaultGeminiModel    = "gemini-3.1-flash-image-preview"
	defaultFolder         = "exercise-templates"
	defaultTestNames      = "Ab Scissors,Ab Wheel"
	defaultTimeout        = 30 * time.Minute
	defaultHTTPTimeout    = 5 * time.Minute
	defaultReferenceImage = "cmd/exercise-template-images/style-reference.jpg"
)

type config struct {
	all            bool
	confirm        bool
	onlyMissing    bool
	names          []string
	limit          int
	delay          time.Duration
	model          string
	folder         string
	apiKey         string
	dbDSN          string
	storage        objectstorage.Config
	saveDir        string
	skipUpload     bool
	queryTimeout   time.Duration
	referencePath  string
	referenceImage *referenceImage
}

type referenceImage struct {
	Data     []byte
	MIMEType string
}

type retryableError struct{ err error }

func (r *retryableError) Error() string { return r.err.Error() }
func (r *retryableError) Unwrap() error { return r.err }

func retryable(err error) error {
	if err == nil {
		return nil
	}
	return &retryableError{err: err}
}

func isRetryable(err error) bool {
	var r *retryableError
	return errors.As(err, &r)
}

type exerciseTemplate struct {
	ID                    uuid.UUID
	NameEn                string
	NameHr                string
	DescriptionEn         string
	DescriptionHr         string
	Modality              string
	PrimaryMuscleGroups   []string
	SecondaryMuscleGroups []string
	Equipments            []string
	ImageURL              *string
}

type geminiClient struct {
	apiKey    string
	model     string
	http      *http.Client
	reference *referenceImage
}

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string) error {
	if err := loadEnvFiles(); err != nil {
		return err
	}

	cfg, err := parseConfig(args)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, cfg.queryTimeout)
	defer cancel()

	gormDB, err := gorm.Open(postgres.Open(cfg.dbDSN), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}

	sqlDB, err := gormDB.DB()
	if err != nil {
		return fmt.Errorf("get database handle: %w", err)
	}
	// Pool tuning per .steering/core/conventions.md. Conservative values for a single-process
	// batch job that runs for hours: enough headroom for transient retries, short enough
	// lifetimes that we don't accumulate stale connections.
	sqlDB.SetMaxIdleConns(2)
	sqlDB.SetMaxOpenConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	defer func() {
		if closeErr := sqlDB.Close(); closeErr != nil {
			log.Printf("close database: %v", closeErr)
		}
	}()

	templates, err := loadTemplates(ctx, gormDB, &cfg)
	if err != nil {
		return err
	}
	if len(templates) == 0 {
		return errors.New("no exercise templates matched the requested selection")
	}

	log.Printf("matched %d exercise template(s)", len(templates))
	for i := range templates {
		log.Printf("- %s (%s)", templates[i].NameEn, templates[i].ID)
	}

	if !cfg.confirm {
		log.Printf("dry run only; rerun with -confirm to generate, upload, update image_url, and delete old images")
		return nil
	}
	if cfg.apiKey == "" {
		return errors.New("GEMINI_API_KEY is required when -confirm is set")
	}

	gemini := geminiClient{
		apiKey:    cfg.apiKey,
		model:     cfg.model,
		http:      &http.Client{Timeout: defaultHTTPTimeout},
		reference: cfg.referenceImage,
	}
	if gemini.reference != nil {
		log.Printf("using reference image (%d bytes, %s) as style anchor", len(gemini.reference.Data), gemini.reference.MIMEType)
	}

	var storage objectstorage.UploadService
	if !cfg.skipUpload {
		storage, err = objectstorage.NewUploadService(ctx, &cfg.storage)
		if err != nil {
			return fmt.Errorf("init object storage: %w", err)
		}
	}

	var failures []string
	for i := range templates {
		tmpl := &templates[i]
		if i > 0 && cfg.delay > 0 {
			time.Sleep(cfg.delay)
		}

		log.Printf("[%d/%d] generating image for %s", i+1, len(templates), tmpl.NameEn)
		if err := processTemplate(ctx, gemini, storage, gormDB, &cfg, tmpl); err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return fmt.Errorf("aborted at %s: %w", tmpl.NameEn, err)
			}
			log.Printf("FAILED %s (%s): %v", tmpl.NameEn, tmpl.ID, err)
			failures = append(failures, fmt.Sprintf("%s (%s): %v", tmpl.NameEn, tmpl.ID, err))
			continue
		}
	}

	if len(failures) > 0 {
		log.Printf("completed with %d failure(s) out of %d template(s); rerun with -only-missing to retry just those:", len(failures), len(templates))
		for _, f := range failures {
			log.Printf("  - %s", f)
		}
		return fmt.Errorf("%d template(s) failed", len(failures))
	}
	log.Printf("completed all %d template(s) successfully", len(templates))
	return nil
}

func processTemplate(ctx context.Context, gemini geminiClient, storage objectstorage.UploadService, gormDB *gorm.DB, cfg *config, tmpl *exerciseTemplate) error {
	image, err := gemini.GenerateExerciseImage(ctx, buildPrompt(tmpl))
	if err != nil {
		return fmt.Errorf("generate image: %w", err)
	}

	if cfg.saveDir != "" {
		if err := saveImage(cfg.saveDir, tmpl, image); err != nil {
			return fmt.Errorf("save generated image: %w", err)
		}
	}

	if cfg.skipUpload {
		log.Printf("generated %s locally; skipping upload and DB update", tmpl.NameEn)
		return nil
	}

	imageURL, err := storage.UploadBytes(ctx, image.Data, cfg.folder, image.Extension(), image.MIMEType)
	if err != nil {
		return fmt.Errorf("upload image: %w", err)
	}

	if err := updateTemplateImage(ctx, gormDB, tmpl.ID, imageURL); err != nil {
		if cleanupErr := storage.DeleteFileByURL(ctx, imageURL); cleanupErr != nil {
			log.Printf("failed to delete newly uploaded image after DB update failure: %v", cleanupErr)
		}
		return fmt.Errorf("update image_url: %w", err)
	}

	if tmpl.ImageURL != nil && strings.TrimSpace(*tmpl.ImageURL) != "" {
		if err := storage.DeleteFileByURL(ctx, *tmpl.ImageURL); err != nil {
			log.Printf("failed to delete old image for %s (%s): %v", tmpl.NameEn, *tmpl.ImageURL, err)
		}
	}

	log.Printf("attached %s -> %s", tmpl.NameEn, imageURL)
	return nil
}

func loadEnvFiles() error {
	for _, path := range []string{".env", "cmd/api/.env", "myfitnessgoals-api/cmd/api/.env"} {
		err := godotenv.Load(path)
		if err == nil || errors.Is(err, os.ErrNotExist) {
			continue
		}
		return fmt.Errorf("load %s: %w", path, err)
	}
	return nil
}

func parseConfig(args []string) (config, error) {
	fs := flag.NewFlagSet("exercise-template-images", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var names string
	cfg := config{}
	fs.BoolVar(&cfg.all, "all", false, "process every system exercise template")
	fs.BoolVar(&cfg.confirm, "confirm", false, "perform generation, upload, DB update, and old image deletion")
	fs.BoolVar(&cfg.onlyMissing, "only-missing", false, "skip templates that already have a non-empty image_url (use to resume after a partial run)")
	fs.StringVar(&names, "names", defaultTestNames, "comma-separated exercise template names to process")
	fs.IntVar(&cfg.limit, "limit", 0, "optional max number of templates to process")
	fs.DurationVar(&cfg.delay, "delay", time.Second, "delay between Gemini calls")
	fs.StringVar(&cfg.model, "model", envOrDefault("GEMINI_IMAGE_MODEL", defaultGeminiModel), "Gemini image model")
	fs.StringVar(&cfg.folder, "folder", defaultFolder, "object storage folder")
	fs.StringVar(&cfg.saveDir, "save-dir", "", "optional directory for generated local copies")
	fs.BoolVar(&cfg.skipUpload, "skip-upload", false, "generate and save locally without updating storage or database")
	fs.DurationVar(&cfg.queryTimeout, "timeout", defaultTimeout, "overall command timeout")
	fs.StringVar(&cfg.referencePath, "reference-image", defaultReferenceImage, "path to a style-anchor image sent with every Gemini request; set to empty string to disable")

	if err := fs.Parse(args); err != nil {
		return config{}, err
	}
	if cfg.all && strings.TrimSpace(names) != defaultTestNames {
		return config{}, errors.New("use either -all or -names, not both")
	}

	cfg.names = parseNameList(names)
	if !cfg.all && len(cfg.names) == 0 {
		return config{}, errors.New("-names must include at least one name unless -all is set")
	}
	if cfg.limit < 0 {
		return config{}, errors.New("-limit must be >= 0")
	}

	cfg.apiKey = strings.TrimSpace(os.Getenv("GEMINI_API_KEY"))
	cfg.dbDSN = databaseDSNFromEnv()
	if cfg.dbDSN == "" {
		return config{}, errors.New("database configuration is missing: set DB_DIRECT_URL or DATABASE_URL, or provide DB_HOST, DB_USER, DB_PASSWORD, DB_NAME, DB_PORT, and DB_SSLMODE")
	}

	cfg.storage = objectstorage.Config{
		AccessKey: strings.TrimSpace(os.Getenv("DO_SPACES_ACCESS_KEY")),
		SecretKey: os.Getenv("DO_SPACES_SECRET_KEY"),
		Bucket:    strings.TrimSpace(os.Getenv("DO_SPACES_BUCKET")),
		Endpoint:  strings.TrimSpace(os.Getenv("DO_SPACES_ENDPOINT")),
		Region:    strings.TrimSpace(os.Getenv("DO_SPACES_REGION")),
	}
	if !cfg.skipUpload {
		if err := validateStorageConfig(&cfg.storage); err != nil {
			return config{}, err
		}
	}

	if cfg.referencePath != "" {
		ref, err := loadReferenceImage(cfg.referencePath)
		if err != nil {
			return config{}, fmt.Errorf("load reference image: %w", err)
		}
		cfg.referenceImage = ref
	}

	return cfg, nil
}

func loadReferenceImage(path string) (*referenceImage, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	mime := "image/png"
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg":
		mime = "image/jpeg"
	case ".webp":
		mime = "image/webp"
	case ".png":
		mime = "image/png"
	}
	return &referenceImage{Data: data, MIMEType: mime}, nil
}

func databaseDSNFromEnv() string {
	if value := firstEnv("DB_DIRECT_URL", "DATABASE_URL"); value != "" {
		return ensureDatabaseTimezoneUTC(value)
	}

	host := strings.TrimSpace(os.Getenv("DB_HOST"))
	user := strings.TrimSpace(os.Getenv("DB_USER"))
	password := os.Getenv("DB_PASSWORD")
	name := strings.TrimSpace(os.Getenv("DB_NAME"))
	port := strings.TrimSpace(os.Getenv("DB_PORT"))
	sslMode := strings.TrimSpace(os.Getenv("DB_SSLMODE"))
	if host == "" || user == "" || name == "" || port == "" || sslMode == "" {
		return ""
	}

	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC", host, user, password, name, port, sslMode)
}

func ensureDatabaseTimezoneUTC(dsn string) string {
	trimmed := strings.TrimSpace(dsn)
	if trimmed == "" {
		return ""
	}

	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "postgres://") || strings.HasPrefix(lower, "postgresql://") {
		parsed, err := url.Parse(trimmed)
		if err != nil {
			return trimmed
		}
		query := parsed.Query()
		if query.Has("timezone") || query.Has("TimeZone") || query.Has("time_zone") {
			return trimmed
		}
		query.Set("timezone", "UTC")
		parsed.RawQuery = query.Encode()
		return parsed.String()
	}

	lower = strings.ToLower(trimmed)
	if strings.Contains(lower, "timezone=") || strings.Contains(lower, "time_zone=") {
		return trimmed
	}
	return trimmed + " TimeZone=UTC"
}

func firstEnv(keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			return value
		}
	}
	return ""
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func parseNameList(raw string) []string {
	parts := strings.Split(raw, ",")
	names := make([]string, 0, len(parts))
	seen := map[string]bool{}
	for _, part := range parts {
		name := strings.TrimSpace(part)
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if seen[key] {
			continue
		}
		seen[key] = true
		names = append(names, name)
	}
	return names
}

func validateStorageConfig(cfg *objectstorage.Config) error {
	missing := []string{}
	if cfg.AccessKey == "" {
		missing = append(missing, "DO_SPACES_ACCESS_KEY")
	}
	if cfg.SecretKey == "" {
		missing = append(missing, "DO_SPACES_SECRET_KEY")
	}
	if cfg.Bucket == "" {
		missing = append(missing, "DO_SPACES_BUCKET")
	}
	if cfg.Endpoint == "" {
		missing = append(missing, "DO_SPACES_ENDPOINT")
	}
	if cfg.Region == "" {
		missing = append(missing, "DO_SPACES_REGION")
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing storage configuration: %s", strings.Join(missing, ", "))
	}
	return nil
}

func loadTemplates(ctx context.Context, gormDB *gorm.DB, cfg *config) ([]exerciseTemplate, error) {
	query := gormDB.WithContext(ctx).
		Model(&db.ExerciseTemplate{}).
		Where("created_by IS NULL AND deleted_at IS NULL")

	if cfg.onlyMissing {
		query = query.Where("image_url IS NULL OR LENGTH(TRIM(image_url)) = 0")
	}

	if !cfg.all {
		lowerNames := make([]string, len(cfg.names))
		for i, name := range cfg.names {
			lowerNames[i] = strings.ToLower(name)
		}
		query = query.Where("(LOWER(name_en) IN ? OR LOWER(name_hr) IN ?)", lowerNames, lowerNames)
	}

	if cfg.limit > 0 {
		query = query.Limit(cfg.limit)
	}

	var rows []db.ExerciseTemplate
	if err := query.Order("name_en ASC").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("load exercise templates: %w", err)
	}

	templates := make([]exerciseTemplate, 0, len(rows))
	for i := range rows {
		row := &rows[i]
		templates = append(templates, exerciseTemplate{
			ID:                    row.Id,
			NameEn:                row.NameEn,
			NameHr:                row.NameHr,
			DescriptionEn:         row.DescriptionEn,
			DescriptionHr:         row.DescriptionHr,
			Modality:              row.Modality,
			PrimaryMuscleGroups:   []string(row.PrimaryMuscleGroups),
			SecondaryMuscleGroups: []string(row.SecondaryMuscleGroups),
			Equipments:            []string(row.Equipments),
			ImageURL:              row.ImageUrl,
		})
	}

	if !cfg.all {
		missing := missingNames(cfg.names, templates)
		if len(missing) > 0 {
			return nil, fmt.Errorf("exercise templates not found: %s", strings.Join(missing, ", "))
		}
	}

	return templates, nil
}

func missingNames(requested []string, templates []exerciseTemplate) []string {
	found := map[string]bool{}
	for i := range templates {
		found[strings.ToLower(templates[i].NameEn)] = true
		found[strings.ToLower(templates[i].NameHr)] = true
	}

	missing := []string{}
	for _, name := range requested {
		if !found[strings.ToLower(name)] {
			missing = append(missing, name)
		}
	}
	return missing
}

func buildPrompt(tmpl *exerciseTemplate) string {
	primary := strings.Join(sortedCopy(tmpl.PrimaryMuscleGroups), ", ")
	equipment := strings.Join(sortedCopy(tmpl.Equipments), ", ")
	if primary == "" {
		primary = "the main working muscles"
	}
	if equipment == "" {
		equipment = "none"
	}
	modality := strings.TrimSpace(tmpl.Modality)
	if modality == "" {
		modality = "general fitness movement"
	}

	return fmt.Sprintf(`A clean flat vector fitness illustration on a pure white background (#FFFFFF).

Exercise: %s
Movement category: %s
Primary muscles engaged: %s
Equipment: %s

Mannequin (identical in every illustration):
- Neutral light-gray body, faceless head, no hair, no accessories.
- Identical fitted dark charcoal short-sleeve top, dark charcoal shorts, white low-profile shoes.
- Same body proportions and same visual scale in every image.

Pose: show the peak-effort phase of the movement — top of the contraction for strength exercises, mid-stride for cardio, deepest end-range for mobility. One unambiguous silhouette, instantly readable as this specific exercise.

Composition: square 1:1 canvas, orthographic three-quarter view, no perspective distortion. Figure centered, occupying about 72%% of canvas height for standing or kneeling exercises and about 58%% for floor exercises. No floor line, no scenery, no horizon.

Style: flat vector illustration, smooth shapes, consistent thin black outlines, flat fills. One accent color #0E5D8F used only to indicate the active muscle or motion direction. Equipment rendered in simple dark-gray flat shapes at realistic scale relative to the mannequin. Minimal soft shadow directly beneath contact points only.

Avoid: text, labels, logos, watermarks, faces, hair, photorealism, 3D render, multiple figures, colored or patterned outfits, oversized or undersized equipment.`, tmpl.NameEn, modality, primary, equipment)
}

func sortedCopy(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" && !strings.EqualFold(value, "none") {
			result = append(result, value)
		}
	}
	sort.Strings(result)
	return result
}

type generatedImage struct {
	Data     []byte
	MIMEType string
}

func (img generatedImage) Extension() string {
	switch strings.ToLower(img.MIMEType) {
	case "image/jpeg", "image/jpg":
		return ".jpg"
	case "image/webp":
		return ".webp"
	default:
		return ".png"
	}
}

func (c geminiClient) GenerateExerciseImage(ctx context.Context, prompt string) (generatedImage, error) {
	backoffs := []time.Duration{0, 5 * time.Second, 15 * time.Second, 45 * time.Second}
	var lastErr error
	for attempt, wait := range backoffs {
		if wait > 0 {
			log.Printf("gemini retry %d/%d after %s: %v", attempt, len(backoffs)-1, wait, lastErr)
			select {
			case <-ctx.Done():
				return generatedImage{}, ctx.Err()
			case <-time.After(wait):
			}
		}
		img, err := c.generateOnce(ctx, prompt)
		if err == nil {
			return img, nil
		}
		if !isRetryable(err) {
			return generatedImage{}, err
		}
		lastErr = err
	}
	return generatedImage{}, fmt.Errorf("gemini exhausted retries: %w", lastErr)
}

func (c geminiClient) generateOnce(ctx context.Context, prompt string) (generatedImage, error) {
	endpoint := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent", url.PathEscape(c.model))

	parts := []map[string]interface{}{}
	if c.reference != nil {
		parts = append(parts,
			map[string]interface{}{
				"inlineData": map[string]string{
					"mimeType": c.reference.MIMEType,
					"data":     base64.StdEncoding.EncodeToString(c.reference.Data),
				},
			},
			map[string]interface{}{
				"text": "Match the exact illustration style, character design, outfit, color palette, line work, accent color usage, composition, and background of the attached reference image. The new image must look like it belongs to the same library.",
			},
		)
	}
	parts = append(parts, map[string]interface{}{"text": prompt})

	payload := map[string]interface{}{
		"contents": []map[string]interface{}{
			{"parts": parts},
		},
		"generationConfig": map[string]interface{}{
			"responseModalities": []string{"IMAGE"},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return generatedImage{}, fmt.Errorf("marshal Gemini request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return generatedImage{}, fmt.Errorf("create Gemini request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return generatedImage{}, retryable(fmt.Errorf("call Gemini: %w", err))
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return generatedImage{}, retryable(fmt.Errorf("read Gemini response: %w", err))
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		statusErr := fmt.Errorf("gemini returned %s: %s", resp.Status, truncate(string(respBody), 800))
		if shouldRetryStatus(resp.StatusCode) {
			return generatedImage{}, retryable(statusErr)
		}
		return generatedImage{}, statusErr
	}

	image, err := parseGeminiImage(respBody)
	if err != nil {
		if errors.Is(err, errNoImageData) {
			return generatedImage{}, retryable(err)
		}
		return generatedImage{}, err
	}
	return image, nil
}

func shouldRetryStatus(code int) bool {
	if code >= 500 {
		return true
	}
	return code == http.StatusRequestTimeout || code == http.StatusTooManyRequests
}

func parseGeminiImage(respBody []byte) (generatedImage, error) {
	var response struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					InlineData *struct {
						MIMEType string `json:"mimeType"`
						Data     string `json:"data"`
					} `json:"inlineData"`
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return generatedImage{}, fmt.Errorf("decode Gemini response: %w", err)
	}

	textParts := []string{}
	for _, candidate := range response.Candidates {
		for _, part := range candidate.Content.Parts {
			if part.InlineData == nil {
				if strings.TrimSpace(part.Text) != "" {
					textParts = append(textParts, strings.TrimSpace(part.Text))
				}
				continue
			}

			data, err := base64.StdEncoding.DecodeString(part.InlineData.Data)
			if err != nil {
				return generatedImage{}, fmt.Errorf("decode Gemini image data: %w", err)
			}
			mimeType := strings.TrimSpace(part.InlineData.MIMEType)
			if mimeType == "" {
				mimeType = "image/png"
			}
			return generatedImage{Data: data, MIMEType: mimeType}, nil
		}
	}

	if len(textParts) > 0 {
		return generatedImage{}, fmt.Errorf("%w; text response: %s", errNoImageData, truncate(strings.Join(textParts, " "), 500))
	}
	return generatedImage{}, errNoImageData
}

var errNoImageData = errors.New("gemini did not return image data")

func truncate(value string, maxLen int) string {
	if len(value) <= maxLen {
		return value
	}
	return value[:maxLen] + "..."
}

func updateTemplateImage(ctx context.Context, gormDB *gorm.DB, id uuid.UUID, imageURL string) error {
	result := gormDB.WithContext(ctx).
		Model(&db.ExerciseTemplate{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Updates(map[string]interface{}{
			"image_url":  imageURL,
			"updated_at": time.Now().UTC(),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("template %s was not updated", id)
	}
	return nil
}

func saveImage(dir string, tmpl *exerciseTemplate, image generatedImage) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	name := slugify(tmpl.NameEn)
	if name == "" {
		name = tmpl.ID.String()
	}
	path := filepath.Join(dir, name+image.Extension())
	return os.WriteFile(path, image.Data, 0o644)
}

func slugify(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var builder strings.Builder
	lastDash := false
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			builder.WriteRune(r)
			lastDash = false
		case r >= '0' && r <= '9':
			builder.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && builder.Len() > 0 {
				builder.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(builder.String(), "-")
}
