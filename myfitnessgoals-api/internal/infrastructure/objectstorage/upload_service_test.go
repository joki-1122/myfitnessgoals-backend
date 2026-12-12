package objectstorage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// extractKeyFromURL replicates the URL-parsing logic inside DeleteFileByURL.
// It is extracted here so the key-extraction algorithm can be unit-tested
// without requiring a live S3 client.
// ---------------------------------------------------------------------------
func extractKeyFromURL(fileURL string) (string, error) {
	u, err := url.Parse(fileURL)
	if err != nil {
		return "", fmt.Errorf("invalid file URL: %w", err)
	}

	key := u.Path
	if key != "" && key[0] == '/' {
		key = key[1:]
	}

	return key, nil
}

// ---------------------------------------------------------------------------
// constructUploadURL replicates the URL construction inside UploadFile.
// ---------------------------------------------------------------------------
func constructUploadURL(bucket, region, key string) string {
	return fmt.Sprintf("https://%s.%s.digitaloceanspaces.com/%s", bucket, region, key)
}

// ---------------------------------------------------------------------------
// constructDeleteImageKey replicates the key construction inside DeleteImage.
// ---------------------------------------------------------------------------
func constructDeleteImageKey(folderName string, id uuid.UUID, extension string) string {
	fileName := fmt.Sprintf("%s%s", id.String(), extension)
	return fmt.Sprintf("%s/%s", folderName, fileName)
}

// ---------------------------------------------------------------------------
// constructUploadKey replicates the key construction inside UploadFile.
// ---------------------------------------------------------------------------
func constructUploadKey(folderName, fileName string) string {
	return fmt.Sprintf("%s/%s", folderName, fileName)
}

// ===========================================================================
// extractKeyFromURL tests – validates DeleteFileByURL URL parsing logic
// ===========================================================================

func TestExtractKeyFromURL(t *testing.T) {
	tests := []struct {
		name        string
		fileURL     string
		wantKey     string
		wantErr     bool
		errContains string
	}{
		{
			name:    "standard DigitalOcean Spaces URL",
			fileURL: "https://my-bucket.nyc3.digitaloceanspaces.com/profiles/550e8400-e29b-41d4-a716-446655440000.jpg",
			wantKey: "profiles/550e8400-e29b-41d4-a716-446655440000.jpg",
		},
		{
			name:    "URL with nested folder path",
			fileURL: "https://my-bucket.nyc3.digitaloceanspaces.com/workouts/user123/exercise456.png",
			wantKey: "workouts/user123/exercise456.png",
		},
		{
			name:    "URL with deeply nested path",
			fileURL: "https://my-bucket.nyc3.digitaloceanspaces.com/a/b/c/d/file.jpg",
			wantKey: "a/b/c/d/file.jpg",
		},
		{
			name:    "URL with file at root (no folder)",
			fileURL: "https://my-bucket.nyc3.digitaloceanspaces.com/file.jpg",
			wantKey: "file.jpg",
		},
		{
			name:    "URL with query parameters",
			fileURL: "https://my-bucket.nyc3.digitaloceanspaces.com/profiles/image.jpg?versionId=abc123",
			wantKey: "profiles/image.jpg",
		},
		{
			name:    "URL with fragment",
			fileURL: "https://my-bucket.nyc3.digitaloceanspaces.com/profiles/image.jpg#section",
			wantKey: "profiles/image.jpg",
		},
		{
			name:    "URL with encoded spaces in filename (url.Parse decodes them)",
			fileURL: "https://my-bucket.nyc3.digitaloceanspaces.com/profiles/my%20image.jpg",
			wantKey: "profiles/my image.jpg",
		},
		{
			name:    "URL with multiple encoded characters (url.Parse decodes them)",
			fileURL: "https://my-bucket.nyc3.digitaloceanspaces.com/profiles/file%20with%20spaces%26amp.png",
			wantKey: "profiles/file with spaces&amp.png",
		},
		{
			name:    "HTTP (not HTTPS) URL",
			fileURL: "http://my-bucket.nyc3.digitaloceanspaces.com/profiles/image.jpg",
			wantKey: "profiles/image.jpg",
		},
		{
			name:    "URL with port number",
			fileURL: "https://my-bucket.nyc3.digitaloceanspaces.com:443/profiles/image.jpg",
			wantKey: "profiles/image.jpg",
		},
		{
			name:    "URL with special characters in extension",
			fileURL: "https://my-bucket.nyc3.digitaloceanspaces.com/profiles/image.test.png",
			wantKey: "profiles/image.test.png",
		},
		{
			name:    "empty path returns empty key",
			fileURL: "https://my-bucket.nyc3.digitaloceanspaces.com",
			wantKey: "",
		},
		{
			name:    "trailing slash in path",
			fileURL: "https://my-bucket.nyc3.digitaloceanspaces.com/profiles/",
			wantKey: "profiles/",
		},
		{
			name:    "double slash in path is preserved",
			fileURL: "https://my-bucket.nyc3.digitaloceanspaces.com/profiles//image.jpg",
			wantKey: "profiles//image.jpg",
		},
		{
			name:        "completely invalid URL",
			fileURL:     "://not-a-url",
			wantErr:     true,
			errContains: "invalid file URL",
		},
		{
			name:    "empty string URL parses to empty key",
			fileURL: "",
			wantKey: "",
		},
		{
			name:    "non-S3 hostname still works",
			fileURL: "https://cdn.example.com/images/profile/abc123.jpg",
			wantKey: "images/profile/abc123.jpg",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := extractKeyFromURL(tt.fileURL)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.wantKey, got)
		})
	}
}

// ===========================================================================
// constructUploadURL tests – validates UploadFile URL construction logic
// ===========================================================================

func TestConstructUploadURL(t *testing.T) {
	tests := []struct {
		name    string
		bucket  string
		region  string
		key     string
		wantURL string
	}{
		{
			name:    "standard URL construction",
			bucket:  "my-bucket",
			region:  "nyc3",
			key:     "profiles/550e8400-e29b-41d4-a716-446655440000.jpg",
			wantURL: "https://my-bucket.nyc3.digitaloceanspaces.com/profiles/550e8400-e29b-41d4-a716-446655440000.jpg",
		},
		{
			name:    "SGP1 region",
			bucket:  "fitness-assets",
			region:  "sgp1",
			key:     "workouts/exercise.png",
			wantURL: "https://fitness-assets.sgp1.digitaloceanspaces.com/workouts/exercise.png",
		},
		{
			name:    "AMS3 region",
			bucket:  "my-app",
			region:  "ams3",
			key:     "avatars/user123.jpg",
			wantURL: "https://my-app.ams3.digitaloceanspaces.com/avatars/user123.jpg",
		},
		{
			name:    "bucket with hyphens",
			bucket:  "my-fitness-goals",
			region:  "nyc3",
			key:     "profiles/image.jpg",
			wantURL: "https://my-fitness-goals.nyc3.digitaloceanspaces.com/profiles/image.jpg",
		},
		{
			name:    "key with multiple folder levels",
			bucket:  "bucket",
			region:  "nyc3",
			key:     "a/b/c/d/e/file.png",
			wantURL: "https://bucket.nyc3.digitaloceanspaces.com/a/b/c/d/e/file.png",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := constructUploadURL(tt.bucket, tt.region, tt.key)
			assert.Equal(t, tt.wantURL, got)

			// Verify the URL is parseable and round-trips back to the same key
			parsed, err := url.Parse(got)
			require.NoError(t, err)
			extractedKey := parsed.Path
			if extractedKey != "" && extractedKey[0] == '/' {
				extractedKey = extractedKey[1:]
			}
			assert.Equal(t, tt.key, extractedKey, "URL should round-trip to the original key")
		})
	}
}

// ===========================================================================
// constructDeleteImageKey tests – validates DeleteImage key construction
// ===========================================================================

func TestConstructDeleteImageKey(t *testing.T) {
	testUUID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")

	tests := []struct {
		name      string
		folder    string
		id        uuid.UUID
		extension string
		wantKey   string
	}{
		{
			name:      "JPEG profile image",
			folder:    "profiles",
			id:        testUUID,
			extension: ".jpg",
			wantKey:   "profiles/550e8400-e29b-41d4-a716-446655440000.jpg",
		},
		{
			name:      "PNG workout image",
			folder:    "workouts",
			id:        testUUID,
			extension: ".png",
			wantKey:   "workouts/550e8400-e29b-41d4-a716-446655440000.png",
		},
		{
			name:      "nested folder with GIF",
			folder:    "assets/images",
			id:        testUUID,
			extension: ".gif",
			wantKey:   "assets/images/550e8400-e29b-41d4-a716-446655440000.gif",
		},
		{
			name:      "extension without leading dot",
			folder:    "profiles",
			id:        testUUID,
			extension: "jpg",
			wantKey:   "profiles/550e8400-e29b-41d4-a716-446655440000jpg",
		},
		{
			name:      "empty extension",
			folder:    "profiles",
			id:        testUUID,
			extension: "",
			wantKey:   "profiles/550e8400-e29b-41d4-a716-446655440000",
		},
		{
			name:      "empty folder produces leading slash before filename",
			folder:    "",
			id:        testUUID,
			extension: ".jpg",
			wantKey:   "/550e8400-e29b-41d4-a716-446655440000.jpg",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := constructDeleteImageKey(tt.folder, tt.id, tt.extension)
			assert.Equal(t, tt.wantKey, got)
		})
	}
}

// ===========================================================================
// constructUploadKey tests – validates UploadFile key construction
// ===========================================================================

func TestConstructUploadKey(t *testing.T) {
	tests := []struct {
		name     string
		folder   string
		fileName string
		wantKey  string
	}{
		{
			name:     "profile folder with UUID filename",
			folder:   "profiles",
			fileName: "550e8400-e29b-41d4-a716-446655440000.jpg",
			wantKey:  "profiles/550e8400-e29b-41d4-a716-446655440000.jpg",
		},
		{
			name:     "nested folder",
			folder:   "workouts/user123",
			fileName: "exercise.png",
			wantKey:  "workouts/user123/exercise.png",
		},
		{
			name:     "empty folder uses file at root",
			folder:   "",
			fileName: "image.jpg",
			wantKey:  "/image.jpg",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := constructUploadKey(tt.folder, tt.fileName)
			assert.Equal(t, tt.wantKey, got)
		})
	}
}

// ===========================================================================
// URL round-trip tests – ensure UploadFile URLs can be parsed by DeleteFileByURL
// ===========================================================================

func TestUploadAndDeleteURLRoundTrip(t *testing.T) {
	tests := []struct {
		name   string
		bucket string
		region string
		folder string
		ext    string
	}{
		{
			name:   "JPEG in profiles",
			bucket: "my-bucket",
			region: "nyc3",
			folder: "profiles",
			ext:    ".jpg",
		},
		{
			name:   "PNG in workouts subfolder",
			bucket: "fitness-assets",
			region: "sgp1",
			folder: "workouts/exercises",
			ext:    ".png",
		},
		{
			name:   "GIF at root folder",
			bucket: "cdn",
			region: "ams3",
			folder: "",
			ext:    ".gif",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate what UploadFile does: generate UUID-based key and URL
			generatedUUID := uuid.New()
			fileName := generatedUUID.String() + tt.ext
			key := constructUploadKey(tt.folder, fileName)
			uploadURL := constructUploadURL(tt.bucket, tt.region, key)

			// Simulate what DeleteFileByURL does: parse the URL and extract the key
			extractedKey, err := extractKeyFromURL(uploadURL)
			require.NoError(t, err)

			// The extracted key must match the original key used for upload
			assert.Equal(t, key, extractedKey,
				"DeleteFileByURL key extraction must match the UploadFile key")
		})
	}
}

// ===========================================================================
// DeleteImage key matches DeleteFileByURL key extraction
// ===========================================================================

func TestDeleteImageAndDeleteFileByKeyConsistency(t *testing.T) {
	bucket := "my-bucket"
	region := "nyc3"
	folder := "profiles"
	testID := uuid.New()
	extension := ".jpg"

	// Simulate DeleteImage key construction
	deleteImageKey := constructDeleteImageKey(folder, testID, extension)

	// Construct the URL that UploadFile would have produced for this key
	uploadURL := constructUploadURL(bucket, region, deleteImageKey)

	// Simulate DeleteFileByURL parsing that URL
	extractedKey, err := extractKeyFromURL(uploadURL)
	require.NoError(t, err)

	assert.Equal(t, deleteImageKey, extractedKey,
		"DeleteFileByURL key extraction must match DeleteImage key construction")
}

// ===========================================================================
// NewUploadService constructor tests
// ===========================================================================

func TestNewUploadService_ValidConfig(t *testing.T) {
	cfg := &Config{
		AccessKey: "test-access-key",
		SecretKey: "test-secret-key",
		Region:    "nyc3",
		Endpoint:  "https://nyc3.digitaloceanspaces.com",
		Bucket:    "my-bucket",
	}

	svc, err := NewUploadService(context.Background(), cfg)
	require.NoError(t, err)
	require.NotNil(t, svc)

	_ = svc
}

func TestNewUploadService_ReturnsUploadServiceInterface(t *testing.T) {
	cfg := &Config{
		AccessKey: "AK",
		SecretKey: "SK",
		Region:    "nyc3",
		Endpoint:  "https://nyc3.digitaloceanspaces.com",
		Bucket:    "bucket",
	}

	svc, err := NewUploadService(context.Background(), cfg)
	require.NoError(t, err)

	// The returned value must implement both interface methods
	assert.Implements(t, (*UploadService)(nil), svc)
}

// ===========================================================================
// Fuzz test for URL parsing – robustness against malformed inputs
// ===========================================================================

func FuzzExtractKeyFromURL(f *testing.F) {
	// Seed with common valid URLs
	f.Add("https://bucket.region.digitaloceanspaces.com/folder/file.jpg")
	f.Add("https://bucket.region.digitaloceanspaces.com/a/b/c/d.png")
	f.Add("https://bucket.region.digitaloceanspaces.com/")
	f.Add("https://bucket.region.digitaloceanspaces.com")
	f.Add("https://bucket.region.digitaloceanspaces.com/profiles/image.jpg?version=1")

	f.Fuzz(func(t *testing.T, input string) {
		// Should not panic on any string input
		key, err := extractKeyFromURL(input)

		if err != nil {
			// Invalid URLs should return an error
			assert.Contains(t, err.Error(), "invalid file URL")
		} else if key != "" {
			// Valid URLs should not have a leading slash in the key
			assert.NotEqual(t, '/', key[0],
				"extracted key must not start with a leading slash")
		}
	})
}

// ===========================================================================
// UploadFile streaming test – verifies the multipart body is streamed to the
// object-storage endpoint in full instead of being buffered/truncated, and
// that the known Content-Length is honoured. A local httptest server stands
// in for DigitalOcean Spaces.
// ===========================================================================

func TestUploadFile_StreamsFullBodyToEndpoint(t *testing.T) {
	const payloadSize = 4 << 20 // 4 MiB — exercises the stream path, small enough for CI

	var (
		receivedBytes int64
		contentLength string
		putPath       string
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		putPath = r.URL.Path
		contentLength = r.Header.Get("Content-Length")
		n, err := io.Copy(io.Discard, r.Body)
		if err != nil {
			t.Errorf("fake Spaces: read request body: %v", err)
		}
		receivedBytes = n
		w.Header().Set("ETag", "\"test-etag\"")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	// Build a real multipart.FileHeader, spilling to temp files (maxMemory 0)
	// the same way a large real upload would.
	payload := bytes.Repeat([]byte{0xAB}, payloadSize)
	var formBuf bytes.Buffer
	mw := multipart.NewWriter(&formBuf)
	part, err := mw.CreateFormFile("file", "demo.mp4")
	require.NoError(t, err)
	_, err = io.Copy(part, bytes.NewReader(payload))
	require.NoError(t, err)
	require.NoError(t, mw.Close())

	mr := multipart.NewReader(bytes.NewReader(formBuf.Bytes()), mw.Boundary())
	form, err := mr.ReadForm(0)
	require.NoError(t, err)
	defer func() {
		assert.NoError(t, form.RemoveAll())
	}()

	require.Len(t, form.File["file"], 1)
	fileHeader := form.File["file"][0]
	require.Equal(t, int64(payloadSize), fileHeader.Size, "FileHeader.Size must reflect the payload")

	client := s3.New(s3.Options{
		BaseEndpoint: aws.String(srv.URL),
		Region:       "us-east-1",
		Credentials:  credentials.NewStaticCredentialsProvider("test-access", "test-secret", ""),
		UsePathStyle: true,
	})
	svc := &spacesUpload{
		cfg:    Config{Bucket: "test-bucket", Region: "us-east-1"},
		client: client,
	}

	gotURL, err := svc.UploadFile(context.Background(), fileHeader, "gallery")
	require.NoError(t, err)

	// The body must reach the endpoint in full, streamed rather than buffered.
	assert.Equal(t, int64(payloadSize), receivedBytes, "endpoint must receive the entire streamed body")
	// When the SDK sends an explicit Content-Length it must match the payload;
	// chunked transfers legitimately omit the header.
	if contentLength != "" {
		assert.Equal(t, strconv.Itoa(payloadSize), contentLength, "explicit Content-Length must equal payload size")
	}
	assert.Contains(t, putPath, "test-bucket", "PUT should target the bucket path")
	assert.Contains(t, gotURL, "/gallery/", "returned URL should include the folder/key")
	assert.Contains(t, gotURL, ".mp4", "returned URL should preserve the file extension")
}
