package controllers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
	qrcode "github.com/skip2/go-qrcode"

	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"
)

// PortfolioPageController serves server-rendered HTML profile pages.
type PortfolioPageController struct {
	service interfaces.PortfolioService
}

func NewPortfolioPage(publicGroup *echo.Group, service interfaces.PortfolioService) *PortfolioPageController {
	ctrl := &PortfolioPageController{service: service}

	profileRateLimiter := echoMiddleware.RateLimiter(echoMiddleware.NewRateLimiterMemoryStoreWithConfig(
		echoMiddleware.RateLimiterMemoryStoreConfig{Rate: 30, Burst: 30, ExpiresIn: 3 * time.Minute},
	))

	publicGroup.GET("/p/:slug", ctrl.renderProfilePage, profileRateLimiter)
	publicGroup.GET("/p/:slug/qr", ctrl.generateQRCode, profileRateLimiter)

	return ctrl
}

// profileTemplateData wraps PublicTrainerProfileDto with extra template fields.
type profileTemplateData struct {
	TrainerName            string
	ProfileImageUrl        string
	Slug                   string
	Headline               string
	Bio                    string
	Phone                  string
	LocationCity           string
	LocationCountry        string
	YearsOfExperience      int
	Certifications         []string
	Languages              []string
	WebsiteUrl             string
	AcceptingClients       bool
	PricePerSession        int
	PricePerMonth          int
	PriceCurrency          string
	SessionDurationMinutes int
	IsVerified             bool
	MemberSince            interface{} // time.Time
	Tags                   interface{}
	SocialLinks            interface{}
	Gallery                interface{}
	Testimonials           interface{}
	Stats                  interface{}
	TrainerId              string
	BaseUrl                string
	IsPreview              bool
}

func (ctrl *PortfolioPageController) renderProfilePage(c echo.Context) error {
	slug := c.Param("slug")
	lang := resolveLanguage(c)
	ctx := c.Request().Context()

	// Try to get profile by slug
	profile, err := ctrl.service.GetPublicProfile(ctx, slug, lang)
	if err != nil {
		// Check if it is a not-found error
		var appErr *errors.AppError
		if asAppErr, ok := err.(*errors.AppError); ok {
			appErr = asAppErr
		}

		if appErr != nil && appErr.HTTPStatus == http.StatusNotFound {
			// Check slug history for redirect
			currentSlug, redirectErr := ctrl.service.ResolveSlugRedirect(ctx, slug)
			if redirectErr == nil && currentSlug != "" {
				return c.Redirect(http.StatusMovedPermanently, "/p/"+currentSlug)
			}

			// Not found at all
			return c.HTML(http.StatusNotFound, notFoundHTML())
		}

		// Unexpected error
		return c.HTML(http.StatusInternalServerError, internalErrorHTML())
	}

	// Record view (fire-and-forget)
	utmSource := c.QueryParam("utm_source")
	utmMedium := c.QueryParam("utm_medium")
	utmCampaign := c.QueryParam("utm_campaign")

	ctrl.service.RecordView(ctx, profile.TrainerId, utmSource, utmMedium, utmCampaign)

	data := profileTemplateData{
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
		TrainerId:              profile.TrainerId.String(),
		BaseUrl:                "https://myfitnessgoals.app",
		IsPreview:              false,
	}

	return c.Render(http.StatusOK, "profile.html", data)
}

func (ctrl *PortfolioPageController) generateQRCode(c echo.Context) error {
	slug := c.Param("slug")
	profileURL := fmt.Sprintf("https://myfitnessgoals.app/p/%s", slug)

	png, err := qrcode.Encode(profileURL, qrcode.Medium, 512)
	if err != nil {
		return c.HTML(http.StatusInternalServerError, internalErrorHTML())
	}

	return c.Blob(http.StatusOK, "image/png", png)
}

func notFoundHTML() string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Profile Not Found - MyFitnessGoals</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
            background: #0f0f1a;
            color: #e0e0e0;
            display: flex;
            align-items: center;
            justify-content: center;
            min-height: 100vh;
            text-align: center;
            padding: 24px;
        }
        .container { max-width: 480px; }
        h1 { font-size: 72px; color: #16a34a; margin-bottom: 16px; }
        h2 { font-size: 24px; margin-bottom: 12px; color: #fff; }
        p { font-size: 16px; color: #9ca3af; margin-bottom: 32px; line-height: 1.6; }
        a {
            display: inline-block;
            background: #16a34a;
            color: #fff;
            padding: 12px 32px;
            border-radius: 8px;
            text-decoration: none;
            font-weight: 600;
            transition: background 0.2s;
        }
        a:hover { background: #15803d; }
    </style>
</head>
<body>
    <div class="container">
        <h1>404</h1>
        <h2>Profile Not Found</h2>
        <p>The trainer profile you are looking for does not exist or has been removed.</p>
        <a href="https://myfitnessgoals.app">Go to MyFitnessGoals</a>
    </div>
</body>
</html>`
}

func internalErrorHTML() string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Something Went Wrong - MyFitnessGoals</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
            background: #0f0f1a;
            color: #e0e0e0;
            display: flex;
            align-items: center;
            justify-content: center;
            min-height: 100vh;
            text-align: center;
            padding: 24px;
        }
        .container { max-width: 480px; }
        h1 { font-size: 72px; color: #ef4444; margin-bottom: 16px; }
        h2 { font-size: 24px; margin-bottom: 12px; color: #fff; }
        p { font-size: 16px; color: #9ca3af; margin-bottom: 32px; line-height: 1.6; }
        a {
            display: inline-block;
            background: #16a34a;
            color: #fff;
            padding: 12px 32px;
            border-radius: 8px;
            text-decoration: none;
            font-weight: 600;
            transition: background 0.2s;
        }
        a:hover { background: #15803d; }
    </style>
</head>
<body>
    <div class="container">
        <h1>500</h1>
        <h2>Something Went Wrong</h2>
        <p>We encountered an unexpected error. Please try again later.</p>
        <a href="https://myfitnessgoals.app">Go to MyFitnessGoals</a>
    </div>
</body>
</html>`
}
