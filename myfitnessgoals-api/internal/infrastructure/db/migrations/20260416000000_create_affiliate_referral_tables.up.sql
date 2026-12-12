CREATE TABLE trainer_affiliates (
    id UUID PRIMARY KEY,
    trainer_id UUID NOT NULL UNIQUE REFERENCES trainers(id) ON DELETE CASCADE,
    account_id UUID NOT NULL UNIQUE REFERENCES accounts(id) ON DELETE CASCADE,
    referral_code VARCHAR(32) NOT NULL UNIQUE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    enrolled_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE trainer_referrals (
    id UUID PRIMARY KEY,
    affiliate_trainer_id UUID NOT NULL REFERENCES trainers(id) ON DELETE CASCADE,
    referred_trainer_id UUID NOT NULL UNIQUE REFERENCES trainers(id) ON DELETE CASCADE,
    code_snapshot VARCHAR(32) NOT NULL,
    status VARCHAR(20) NOT NULL,
    trial_started_at TIMESTAMP NOT NULL,
    trial_ends_at TIMESTAMP NOT NULL,
    converted_at TIMESTAMP NULL,
    expired_at TIMESTAMP NULL,
    stripe_subscription_id VARCHAR(100) NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_trainer_affiliates_referral_code ON trainer_affiliates (referral_code);
CREATE INDEX idx_trainer_referrals_affiliate_status ON trainer_referrals (affiliate_trainer_id, status);
CREATE INDEX idx_trainer_referrals_referred_status ON trainer_referrals (referred_trainer_id, status);
CREATE INDEX idx_trainer_referrals_trial_ends_at ON trainer_referrals (trial_ends_at);

