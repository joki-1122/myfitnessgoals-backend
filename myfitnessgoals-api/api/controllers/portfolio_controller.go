package controllers

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/infrastructure/objectstorage"
)

// --- Request structs ---

type UpdateProfileRequest struct {
	Headline               *string   `json:"headline"`
	Bio                    *string   `json:"bio"`
	Phone                  *string   `json:"phone"`
	LocationCity           *string   `json:"location_city"`
	LocationCountry        *string   `json:"location_country"`
	YearsOfExperience      *int      `json:"years_of_experience"`
	Certifications         *[]string `json:"certifications"`
	Languages              *[]string `json:"languages"`
	WebsiteUrl             *string   `json:"website_url"`
	AcceptingClients       *bool     `json:"accepting_clients"`
	PricePerSession        *int      `json:"price_per_session"`
	PricePerMonth          *int      `json:"price_per_month"`
	PriceCurrency          *string   `json:"price_currency"`
	SessionDurationMinutes *int      `json:"session_duration_minutes"`
}

type PublishRequest struct {
	Published bool `json:"published"`
}

type SetTagsRequest struct {
	TagIds []string `json:"tag_ids"`
}

type AddSocialLinkRequest struct {
	Platform string `json:"platform"`
	Url      string `json:"url"`
}

type UpdateSocialLinkRequest struct {
	Url string `json:"url"`
}

type ReorderGalleryRequest struct {
	OrderedIds []string `json:"ordered_ids"`
}

type AddTestimonialRequest struct {
	ClientName string `json:"client_name"`
	Quote      string `json:"quote"`
	PhotoUrl   string `json:"photo_url"`
}

type UpdateTestimonialRequest struct {
	ClientName string `json:"client_name"`
	Quote      string `json:"quote"`
	PhotoUrl   string `json:"photo_url"`
}

type UpdateSlugRequest struct {
	Slug string `json:"slug"`
}

// --- Controller ---

const (
	maxImageSize = 5 << 20   // 5 MB
	maxVideoSize = 150 << 20 // 150 MB
)

var allowedImageTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

var allowedVideoTypes = map[string]bool{
	"video/mp4":       true,
	"video/quicktime": true,
}

type PortfolioController struct {
	service   interfaces.PortfolioService
	uploadSvc objectstorage.UploadService
}

func NewPortfolio(e *echo.Echo, service interfaces.PortfolioService, uploadSvc objectstorage.UploadService) *PortfolioController {
	ctrl := &PortfolioController{service: service, uploadSvc: uploadSvc}

	// Trainer authenticated routes
	e.GET("/api/v1/trainers/me/portfolio", ctrl.getOrCreateProfile)
	e.PUT("/api/v1/trainers/me/portfolio", ctrl.updateProfile)
	e.PUT("/api/v1/trainers/me/portfolio/publish", ctrl.publishProfile)
	e.PUT("/api/v1/trainers/me/slug", ctrl.updateSlug)
	e.GET("/api/v1/trainers/me/portfolio/analytics", ctrl.getAnalytics)
	e.GET("/api/v1/trainers/me/portfolio/preview", ctrl.previewProfile)

	// Tags (trainer)
	e.PUT("/api/v1/trainers/me/tags", ctrl.setTags)

	// Social links (trainer)
	e.GET("/api/v1/trainers/me/social-links", ctrl.getSocialLinks)
	e.POST("/api/v1/trainers/me/social-links", ctrl.addSocialLink)
	e.PUT("/api/v1/trainers/me/social-links/:id", ctrl.updateSocialLink)
	e.DELETE("/api/v1/trainers/me/social-links/:id", ctrl.deleteSocialLink)

	// Gallery (trainer)
	e.GET("/api/v1/trainers/me/gallery", ctrl.getGalleryAssets)
	e.POST("/api/v1/trainers/me/gallery", ctrl.addGalleryAsset)
	e.DELETE("/api/v1/trainers/me/gallery/:id", ctrl.deleteGalleryAsset)
	e.PUT("/api/v1/trainers/me/gallery/reorder", ctrl.reorderGallery)

	// Testimonials (trainer)
	e.GET("/api/v1/trainers/me/testimonials", ctrl.getTestimonials)
	e.POST("/api/v1/trainers/me/testimonials", ctrl.addTestimonial)
	e.PUT("/api/v1/trainers/me/testimonials/:id", ctrl.updateTestimonial)
	e.DELETE("/api/v1/trainers/me/testimonials/:id", ctrl.deleteTestimonial)

	return ctrl
}

// --- Handlers ---

func (ctrl *PortfolioController) getOrCreateProfile(c echo.Context) error {
	lang := resolveLanguage(c)
	ctx := c.Request().Context()

	result, err := ctrl.service.GetOrCreateProfile(ctx, lang)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ctrl *PortfolioController) updateProfile(c echo.Context) error {
	var req UpdateProfileRequest
	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	cmd := interfaces.UpdateProfileCommand{
		Headline:               req.Headline,
		Bio:                    req.Bio,
		Phone:                  req.Phone,
		LocationCity:           req.LocationCity,
		LocationCountry:        req.LocationCountry,
		YearsOfExperience:      req.YearsOfExperience,
		Certifications:         req.Certifications,
		Languages:              req.Languages,
		WebsiteUrl:             req.WebsiteUrl,
		AcceptingClients:       req.AcceptingClients,
		PricePerSession:        req.PricePerSession,
		PricePerMonth:          req.PricePerMonth,
		PriceCurrency:          req.PriceCurrency,
		SessionDurationMinutes: req.SessionDurationMinutes,
	}

	lang := resolveLanguage(c)
	ctx := c.Request().Context()

	result, err := ctrl.service.UpdateProfile(ctx, &cmd, lang)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ctrl *PortfolioController) publishProfile(c echo.Context) error {
	var req PublishRequest
	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	if err := ctrl.service.PublishProfile(ctx, req.Published); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (ctrl *PortfolioController) updateSlug(c echo.Context) error {
	var req UpdateSlugRequest
	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	if err := ctrl.service.UpdateSlug(ctx, req.Slug); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (ctrl *PortfolioController) getAnalytics(c echo.Context) error {
	ctx := c.Request().Context()

	result, err := ctrl.service.GetAnalytics(ctx)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ctrl *PortfolioController) previewProfile(c echo.Context) error {
	lang := resolveLanguage(c)
	ctx := c.Request().Context()

	profile, err := ctrl.service.GetPreviewProfile(ctx, lang)
	if err != nil {
		return c.HTML(http.StatusInternalServerError, fmt.Sprintf("Error loading preview: %v", err))
	}

	data := profileTemplateData{
		TrainerId:              profile.TrainerId.String(),
		TrainerName:            profile.TrainerName,
		ProfileImageUrl:        profile.ProfileImageUrl,
		Slug:                   profile.Slug,
		Headline:               profile.Headline,
		Bio:                    profile.Bio,
		Phone:                  profile.Phone,
		LocationCity:           profile.LocationCity,
		LocationCountry:        profile.LocationCountry,
		YearsOfExperience:      profile.YearsOfExperience,
		Certifications:         profile.Certifications,
		Languages:              profile.Languages,
		WebsiteUrl:             profile.WebsiteUrl,
		AcceptingClients:       profile.AcceptingClients,
		PricePerSession:        profile.PricePerSession,
		PricePerMonth:          profile.PricePerMonth,
		PriceCurrency:          profile.PriceCurrency,
		SessionDurationMinutes: profile.SessionDurationMinutes,
		IsVerified:             profile.IsVerified,
		MemberSince:            profile.MemberSince,
		Tags:                   profile.Tags,
		SocialLinks:            profile.SocialLinks,
		Gallery:                profile.Gallery,
		Testimonials:           profile.Testimonials,
		Stats:                  profile.Stats,
		BaseUrl:                "https://myfitnessgoals.app",
		IsPreview:              true,
	}

	return c.Render(http.StatusOK, "profile.html", data)
}

func (ctrl *PortfolioController) setTags(c echo.Context) error {
	var req SetTagsRequest
	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	tagIds := make([]uuid.UUID, 0, len(req.TagIds))
	for _, idStr := range req.TagIds {
		id, err := uuid.Parse(idStr)
		if err != nil {
			return errors.NewInvalidUUIDError("tag_ids", err)
		}
		tagIds = append(tagIds, id)
	}

	ctx := c.Request().Context()

	if err := ctrl.service.SetTags(ctx, tagIds); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (ctrl *PortfolioController) getSocialLinks(c echo.Context) error {
	ctx := c.Request().Context()

	result, err := ctrl.service.GetSocialLinks(ctx)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ctrl *PortfolioController) addSocialLink(c echo.Context) error {
	var req AddSocialLinkRequest
	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	result, err := ctrl.service.AddSocialLink(ctx, req.Platform, req.Url)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, result)
}

func (ctrl *PortfolioController) updateSocialLink(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	var req UpdateSocialLinkRequest
	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	result, err := ctrl.service.UpdateSocialLink(ctx, id, req.Url)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ctrl *PortfolioController) deleteSocialLink(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	ctx := c.Request().Context()

	if err := ctrl.service.DeleteSocialLink(ctx, id); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (ctrl *PortfolioController) getGalleryAssets(c echo.Context) error {
	ctx := c.Request().Context()

	result, err := ctrl.service.GetGalleryAssets(ctx)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ctrl *PortfolioController) addGalleryAsset(c echo.Context) error {
	// Extend the connection deadlines before reading the (potentially 150 MB)
	// multipart body, otherwise the global server timeouts kill large uploads
	// mid-transfer. Scoped to this handler so other routes keep strict timeouts.
	extendUploadDeadline(c)

	assetType := c.FormValue("type")
	caption := c.FormValue("caption")

	if assetType != "image" && assetType != "video" {
		return errors.NewValidationError(errors.ErrInvalidFileType, "invalid_asset_type", map[string]interface{}{
			"allowed": []string{"image", "video"},
		})
	}

	file, err := c.FormFile("file")
	if err != nil {
		return errors.NewValidationError(errors.ErrRequiredField, "file_required", map[string]interface{}{
			"field": "file",
		})
	}

	contentType := file.Header.Get("Content-Type")

	if assetType == "image" {
		if !allowedImageTypes[contentType] {
			return errors.NewValidationError(errors.ErrInvalidFileType, "invalid_image_type", map[string]interface{}{
				"allowed": []string{"image/jpeg", "image/png", "image/webp"},
			})
		}
		if file.Size > maxImageSize {
			return errors.NewValidationError(errors.ErrFileTooLarge, "image_too_large", map[string]interface{}{
				"max_bytes": maxImageSize,
			})
		}
	} else {
		if !allowedVideoTypes[contentType] {
			return errors.NewValidationError(errors.ErrInvalidFileType, "invalid_video_type", map[string]interface{}{
				"allowed": []string{"video/mp4", "video/quicktime"},
			})
		}
		if file.Size > maxVideoSize {
			return errors.NewValidationError(errors.ErrFileTooLarge, "video_too_large", map[string]interface{}{
				"max_bytes": maxVideoSize,
			})
		}
	}

	ctx := c.Request().Context()

	uploadedUrl, err := ctrl.uploadSvc.UploadFile(ctx, file, "gallery")
	if err != nil {
		return errors.NewExternalServiceError(errors.ErrStorageError, "upload_failed", err)
	}

	result, err := ctrl.service.AddGalleryAsset(ctx, uploadedUrl, assetType, caption)
	if err != nil {
		// Clean up the orphaned uploaded file
		_ = ctrl.uploadSvc.DeleteFileByURL(ctx, uploadedUrl)
		return err
	}

	return c.JSON(http.StatusCreated, result)
}

func (ctrl *PortfolioController) deleteGalleryAsset(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	ctx := c.Request().Context()

	if err := ctrl.service.DeleteGalleryAsset(ctx, id); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (ctrl *PortfolioController) reorderGallery(c echo.Context) error {
	var req ReorderGalleryRequest
	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	orderedIds := make([]uuid.UUID, 0, len(req.OrderedIds))
	for _, idStr := range req.OrderedIds {
		id, err := uuid.Parse(idStr)
		if err != nil {
			return errors.NewInvalidUUIDError("ordered_ids", err)
		}
		orderedIds = append(orderedIds, id)
	}

	ctx := c.Request().Context()

	if err := ctrl.service.ReorderGallery(ctx, orderedIds); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (ctrl *PortfolioController) getTestimonials(c echo.Context) error {
	ctx := c.Request().Context()

	result, err := ctrl.service.GetTestimonials(ctx)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ctrl *PortfolioController) addTestimonial(c echo.Context) error {
	var req AddTestimonialRequest
	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	result, err := ctrl.service.AddTestimonial(ctx, req.ClientName, req.Quote, req.PhotoUrl)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, result)
}

func (ctrl *PortfolioController) updateTestimonial(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	var req UpdateTestimonialRequest
	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	result, err := ctrl.service.UpdateTestimonial(ctx, id, req.ClientName, req.Quote, req.PhotoUrl)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ctrl *PortfolioController) deleteTestimonial(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	ctx := c.Request().Context()

	if err := ctrl.service.DeleteTestimonial(ctx, id); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

// resolveLanguage extracts the language from the Accept-Language header.
// Returns "hr" for Croatian, "en" for everything else.
func resolveLanguage(c echo.Context) string {
	lang := c.Request().Header.Get("Accept-Language")
	if strings.HasPrefix(lang, "hr") {
		return "hr"
	}
	return "en"
}
