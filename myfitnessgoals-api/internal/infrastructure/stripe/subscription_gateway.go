package stripe

import (
	"context"
	"errors"
	"fmt"

	"myfitnessgoals-api/internal/domain/gateway"
	"myfitnessgoals-api/internal/domain/valueobjects"

	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/checkout/session"
	"github.com/stripe/stripe-go/v82/price"
	"github.com/stripe/stripe-go/v82/subscription"
)

type SubscriptionGateway struct {
	config *Config
}

func NewSubscriptionGateway(config *Config) gateway.SubscriptionGateway {
	return &SubscriptionGateway{config: config}
}

func (g *SubscriptionGateway) CreateCheckoutSession(ctx context.Context, customerID, userID, plan string) (string, error) {
	return g.createCheckoutSession(ctx, customerID, userID, plan, 0)
}

func (g *SubscriptionGateway) CreateTrialCheckoutSession(ctx context.Context, customerID, userID, plan string, trialDays int64) (string, error) {
	return g.createCheckoutSession(ctx, customerID, userID, plan, trialDays)
}

func (g *SubscriptionGateway) createCheckoutSession(ctx context.Context, customerID, userID, plan string, trialDays int64) (string, error) {
	priceID, err := g.config.GetPriceID(plan)
	if err != nil {
		if errors.Is(err, ErrUnknownPlan) {
			return "", fmt.Errorf("invalid plan: %s", plan)
		}
		return "", err
	}

	params := &stripe.CheckoutSessionParams{
		Customer:          stripe.String(customerID),
		ClientReferenceID: stripe.String(userID),
		Mode:              stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		AutomaticTax: &stripe.CheckoutSessionAutomaticTaxParams{
			Enabled: stripe.Bool(true),
		},
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{Price: stripe.String(priceID), Quantity: stripe.Int64(1)},
		},
		SuccessURL: stripe.String(g.config.SuccessURL),
		CancelURL:  stripe.String(g.config.CancelURL),
		CustomerUpdate: &stripe.CheckoutSessionCustomerUpdateParams{
			Address: stripe.String("auto"),
		},
	}

	if trialDays > 0 {
		params.PaymentMethodCollection = stripe.String("always")
		params.SubscriptionData = &stripe.CheckoutSessionSubscriptionDataParams{
			TrialPeriodDays: stripe.Int64(trialDays),
		}
		params.SubscriptionData.AddMetadata("user_id", userID)
	}

	params.Context = ctx
	params.AddMetadata("user_id", userID)

	sess, err := session.New(params)
	if err != nil {
		return "", MapStripeError(err, "create checkout session")
	}

	return sess.URL, nil
}

func (g *SubscriptionGateway) ListPlans(ctx context.Context) ([]gateway.PlanModel, error) {
	// Only fetch prices that are configured for this app
	configuredPriceIDs := map[string]bool{
		g.config.Prices.Starter:  true,
		g.config.Prices.Pro:      true,
		g.config.Prices.Elite:    true,
		g.config.Prices.Business: true,
	}

	params := &stripe.PriceListParams{Active: stripe.Bool(true)}
	params.Context = ctx
	iter := price.List(params)

	var plans []gateway.PlanModel
	for iter.Next() {
		p := iter.Price()
		// Only include prices that are configured for this app
		if !configuredPriceIDs[p.ID] {
			continue
		}
		if p.Recurring != nil {
			plans = append(plans, gateway.PlanModel{
				Name:        g.config.GetPlanName(p.ID),
				Amount:      p.UnitAmount,
				Currency:    string(p.Currency),
				Interval:    string(p.Recurring.Interval),
				ClientLimit: valueobjects.MaxClients(g.config.GetPlanName(p.ID)),
			})
		}
	}

	if err := iter.Err(); err != nil {
		return nil, MapStripeError(err, "list plans")
	}

	return plans, nil
}

func (g *SubscriptionGateway) CancelSubscription(ctx context.Context, stripeSubID string) error {
	params := &stripe.SubscriptionCancelParams{}
	params.Context = ctx
	_, err := subscription.Cancel(stripeSubID, params)
	return MapStripeError(err, "cancel subscription")
}
