package stripe

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// Plan represents a subscription plan type
type Plan string

const (
	FreePlan     Plan = "free"
	StarterPlan  Plan = "starter"
	ProPlan      Plan = "pro"
	BusinessPlan Plan = "business"
	ElitePlan    Plan = "elite"
)

var ErrUnknownPlan = errors.New("unknown subscription plan")

// Config holds all Stripe-related configuration.
// Validated at startup to fail fast on missing values.
type Config struct {
	SecretKey     string
	WebhookSecret string
	SuccessURL    string
	CancelURL     string
	Prices        PriceConfig
}

type PriceConfig struct {
	Starter  string
	Pro      string
	Elite    string
	Business string
}

// LoadConfig loads and validates Stripe configuration from environment variables.
// Returns an error if any required configuration is missing.
//
// SuccessURL / CancelURL are derived from FRONTEND_URL so the per-environment
// frontend host (dev vs production) is the single source of truth — see
// .steering/workflows/payments.md (payments are web-only).
func LoadConfig() (*Config, error) {
	frontendURL := strings.TrimRight(os.Getenv("FRONTEND_URL"), "/")

	cfg := &Config{
		SecretKey:     os.Getenv("STRIPE_SECRET_KEY"),
		WebhookSecret: os.Getenv("STRIPE_WEBHOOK_SECRET"),
		SuccessURL:    frontendURL + "/billing?checkout=success&session_id={CHECKOUT_SESSION_ID}",
		CancelURL:     frontendURL + "/billing?checkout=cancelled",
		Prices: PriceConfig{
			Starter:  os.Getenv("STRIPE_PRICE_STARTER"),
			Pro:      os.Getenv("STRIPE_PRICE_PRO"),
			Elite:    os.Getenv("STRIPE_PRICE_ELITE"),
			Business: os.Getenv("STRIPE_PRICE_BUSINESS"),
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.SecretKey == "" {
		return errors.New("STRIPE_SECRET_KEY is required")
	}
	if c.WebhookSecret == "" {
		return errors.New("STRIPE_WEBHOOK_SECRET is required")
	}
	if os.Getenv("FRONTEND_URL") == "" {
		return errors.New("FRONTEND_URL is required (used to build Stripe checkout success/cancel URLs)")
	}
	if c.Prices.Starter == "" {
		return errors.New("STRIPE_PRICE_STARTER is required")
	}
	if c.Prices.Pro == "" {
		return errors.New("STRIPE_PRICE_PRO is required")
	}
	if c.Prices.Elite == "" {
		return errors.New("STRIPE_PRICE_ELITE is required")
	}
	if c.Prices.Business == "" {
		return errors.New("STRIPE_PRICE_BUSINESS is required")
	}
	return nil
}

// GetPriceID returns the Stripe price ID for a given plan name.
func (c *Config) GetPriceID(plan string) (string, error) {
	switch Plan(plan) {
	case FreePlan:
		return "", errors.New("free plan has no stripe price")
	case StarterPlan:
		return c.Prices.Starter, nil
	case ProPlan:
		return c.Prices.Pro, nil
	case ElitePlan:
		return c.Prices.Elite, nil
	case BusinessPlan:
		return c.Prices.Business, nil
	default:
		return "", fmt.Errorf("%w: %q", ErrUnknownPlan, plan)
	}
}

// GetPlanName returns the plan name for a given Stripe price ID.
func (c *Config) GetPlanName(priceID string) string {
	switch priceID {
	case c.Prices.Starter:
		return string(StarterPlan)
	case c.Prices.Pro:
		return string(ProPlan)
	case c.Prices.Elite:
		return string(ElitePlan)
	case c.Prices.Business:
		return string(BusinessPlan)
	default:
		return "unknown"
	}
}
