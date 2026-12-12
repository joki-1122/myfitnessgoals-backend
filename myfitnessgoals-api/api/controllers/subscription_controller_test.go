package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
)

type stubControllerSubscriptionService struct {
	clientLimit        *dtos.TrainerClientLimitDTO
	subscriptionStatus *dtos.SubscriptionStatusDTO
}

func (s *stubControllerSubscriptionService) Create(_ context.Context, _ *commands.CreateSubscriptionCommand) (*string, error) {
	return nil, nil
}

func (s *stubControllerSubscriptionService) GetPlans(_ context.Context) (any, error) {
	return nil, nil
}

func (s *stubControllerSubscriptionService) ProcessWebhook(_ context.Context, _ []byte, _ string) error {
	return nil
}

func (s *stubControllerSubscriptionService) CheckIsSubscriptionActive(_ context.Context) (bool, error) {
	return true, nil
}

func (s *stubControllerSubscriptionService) GetPlanForTrainer(_ context.Context, _ uuid.UUID) (string, error) {
	return "", nil
}

func (s *stubControllerSubscriptionService) GetTrainerClientLimit(_ context.Context) (*dtos.TrainerClientLimitDTO, error) {
	return s.clientLimit, nil
}

func (s *stubControllerSubscriptionService) GetSubscriptionStatus(_ context.Context) (*dtos.SubscriptionStatusDTO, error) {
	return s.subscriptionStatus, nil
}

func (s *stubControllerSubscriptionService) InvalidateSubscriptionCache(_ context.Context, _ uuid.UUID) {
}

func TestSubscriptionController_GetClientLimit_ReturnsTrainerUsage(t *testing.T) {
	e := echo.New()
	NewSubscription(e, &stubControllerSubscriptionService{
		clientLimit: &dtos.TrainerClientLimitDTO{
			Plan:               "starter",
			CurrentClientCount: 9,
			MaxAllowed:         10,
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions/client-limit", http.NoBody)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	var body dtos.TrainerClientLimitDTO
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
	assert.Equal(t, "starter", body.Plan)
	assert.Equal(t, 9, body.CurrentClientCount)
	assert.Equal(t, 10, body.MaxAllowed)
}

func TestSubscriptionController_GetStatus_ReturnsSubscriptionStatus(t *testing.T) {
	e := echo.New()
	NewSubscription(e, &stubControllerSubscriptionService{
		subscriptionStatus: &dtos.SubscriptionStatusDTO{
			Plan:               "free",
			SubscriptionStatus: "none",
			IsActive:           false,
			CurrentClientCount: 5,
			MaxAllowedClients:  3,
			RequiresUpgrade:    true,
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions/status", http.NoBody)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	var body dtos.SubscriptionStatusDTO
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
	assert.Equal(t, "free", body.Plan)
	assert.Equal(t, "none", body.SubscriptionStatus)
	assert.False(t, body.IsActive)
	assert.True(t, body.RequiresUpgrade)
	assert.Equal(t, 5, body.CurrentClientCount)
	assert.Equal(t, 3, body.MaxAllowedClients)
}
