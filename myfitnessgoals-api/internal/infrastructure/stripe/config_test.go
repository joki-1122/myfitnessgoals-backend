package stripe

import (
	"errors"
	"testing"
)

func TestPlanConstants(t *testing.T) {
	tests := []struct {
		plan Plan
		want string
	}{
		{FreePlan, "free"},
		{StarterPlan, "starter"},
		{ProPlan, "pro"},
		{BusinessPlan, "business"},
		{ElitePlan, "elite"},
	}
	for _, tt := range tests {
		if string(tt.plan) != tt.want {
			t.Errorf("plan constant = %q, want %q", tt.plan, tt.want)
		}
	}
}

func TestGetPriceID(t *testing.T) {
	cfg := &Config{
		Prices: PriceConfig{
			Starter:  "price_starter",
			Pro:      "price_pro",
			Business: "price_business",
			Elite:    "price_elite",
		},
	}

	tests := []struct {
		plan    string
		want    string
		wantErr error
	}{
		{"starter", "price_starter", nil},
		{"pro", "price_pro", nil},
		{"business", "price_business", nil},
		{"elite", "price_elite", nil},
		{"free", "", errors.New("free plan has no stripe price")},
		{"unknown", "", ErrUnknownPlan},
	}
	for _, tt := range tests {
		got, err := cfg.GetPriceID(tt.plan)
		if tt.wantErr != nil {
			if err == nil {
				t.Errorf("GetPriceID(%q): expected error, got nil", tt.plan)
				continue
			}
			if !errors.Is(err, tt.wantErr) && err.Error() != tt.wantErr.Error() {
				t.Errorf("GetPriceID(%q): error = %q, want %q", tt.plan, err, tt.wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("GetPriceID(%q): unexpected error: %v", tt.plan, err)
			continue
		}
		if got != tt.want {
			t.Errorf("GetPriceID(%q) = %q, want %q", tt.plan, got, tt.want)
		}
	}
}

func TestGetPlanName(t *testing.T) {
	cfg := &Config{
		Prices: PriceConfig{
			Starter:  "price_starter",
			Pro:      "price_pro",
			Business: "price_business",
			Elite:    "price_elite",
		},
	}

	tests := []struct {
		priceID string
		want    string
	}{
		{"price_starter", "starter"},
		{"price_pro", "pro"},
		{"price_business", "business"},
		{"price_elite", "elite"},
		{"price_unknown", "unknown"},
	}
	for _, tt := range tests {
		got := cfg.GetPlanName(tt.priceID)
		if got != tt.want {
			t.Errorf("GetPlanName(%q) = %q, want %q", tt.priceID, got, tt.want)
		}
	}
}

func TestValidate_BusinessPriceRequired(t *testing.T) {
	t.Setenv("FRONTEND_URL", "https://app.myfitnessgoals.app")
	cfg := &Config{
		SecretKey:     fakeKey("stripe"),
		WebhookSecret: fakeKey("webhook"),
		Prices: PriceConfig{
			Starter:  "price_starter",
			Pro:      "price_pro",
			Business: "",
			Elite:    "price_elite",
		},
	}
	err := cfg.Validate()
	if err == nil || err.Error() != "STRIPE_PRICE_BUSINESS is required" {
		t.Errorf("Validate() with empty Business price: error = %v, want %q", err, "STRIPE_PRICE_BUSINESS is required")
	}
}

func TestValidate_AllPresent(t *testing.T) {
	t.Setenv("FRONTEND_URL", "https://app.myfitnessgoals.app")
	cfg := &Config{
		SecretKey:     fakeKey("stripe"),
		WebhookSecret: fakeKey("webhook"),
		Prices: PriceConfig{
			Starter:  "price_starter",
			Pro:      "price_pro",
			Business: "price_business",
			Elite:    "price_elite",
		},
	}
	if err := cfg.Validate(); err != nil {
		t.Errorf("Validate() with all fields set: unexpected error %v", err)
	}
}

func TestValidate_FrontendURLRequired(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	cfg := &Config{
		SecretKey:     fakeKey("stripe"),
		WebhookSecret: fakeKey("webhook"),
		Prices: PriceConfig{
			Starter:  "price_starter",
			Pro:      "price_pro",
			Business: "price_business",
			Elite:    "price_elite",
		},
	}
	err := cfg.Validate()
	if err == nil || err.Error() != "FRONTEND_URL is required (used to build Stripe checkout success/cancel URLs)" {
		t.Errorf("Validate() with empty FRONTEND_URL: error = %v, want FRONTEND_URL required error", err)
	}
}

func TestLoadConfig_DerivesCheckoutURLsFromFrontendURL(t *testing.T) {
	t.Setenv("FRONTEND_URL", "https://dev.myfitnessgoals.app")
	t.Setenv("STRIPE_SECRET_KEY", fakeKey("stripe"))
	t.Setenv("STRIPE_WEBHOOK_SECRET", fakeKey("webhook"))
	t.Setenv("STRIPE_PRICE_STARTER", "price_starter")
	t.Setenv("STRIPE_PRICE_PRO", "price_pro")
	t.Setenv("STRIPE_PRICE_ELITE", "price_elite")
	t.Setenv("STRIPE_PRICE_BUSINESS", "price_business")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig: unexpected error %v", err)
	}

	wantSuccess := "https://dev.myfitnessgoals.app/billing?checkout=success&session_id={CHECKOUT_SESSION_ID}"
	if cfg.SuccessURL != wantSuccess {
		t.Errorf("SuccessURL = %q, want %q", cfg.SuccessURL, wantSuccess)
	}

	wantCancel := "https://dev.myfitnessgoals.app/billing?checkout=cancelled"
	if cfg.CancelURL != wantCancel {
		t.Errorf("CancelURL = %q, want %q", cfg.CancelURL, wantCancel)
	}
}

func TestLoadConfig_TrimsFrontendURLTrailingSlash(t *testing.T) {
	t.Setenv("FRONTEND_URL", "https://app.myfitnessgoals.app/")
	t.Setenv("STRIPE_SECRET_KEY", fakeKey("stripe"))
	t.Setenv("STRIPE_WEBHOOK_SECRET", fakeKey("webhook"))
	t.Setenv("STRIPE_PRICE_STARTER", "price_starter")
	t.Setenv("STRIPE_PRICE_PRO", "price_pro")
	t.Setenv("STRIPE_PRICE_ELITE", "price_elite")
	t.Setenv("STRIPE_PRICE_BUSINESS", "price_business")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig: unexpected error %v", err)
	}

	// No double slash before /billing.
	if got := cfg.SuccessURL; got != "https://app.myfitnessgoals.app/billing?checkout=success&session_id={CHECKOUT_SESSION_ID}" {
		t.Errorf("SuccessURL did not normalize trailing slash: %q", got)
	}
}
