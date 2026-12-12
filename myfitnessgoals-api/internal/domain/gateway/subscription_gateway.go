package gateway

import (
	"context"
)

type PlanModel struct {
	Name        string
	Amount      int64
	Currency    string
	Interval    string
	ClientLimit int
}

type SubscriptionGateway interface {
	CreateCheckoutSession(ctx context.Context, customerID, userID, plan string) (string, error)
	CreateTrialCheckoutSession(ctx context.Context, customerID, userID, plan string, trialDays int64) (string, error)
	ListPlans(ctx context.Context) ([]PlanModel, error)
	CancelSubscription(ctx context.Context, stripeSubscriptionID string) error
}
