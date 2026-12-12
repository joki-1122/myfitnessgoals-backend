-- +migrate Up
-- Create payment schema and tables

-- Create payment schema
CREATE SCHEMA IF NOT EXISTS payment;

-- Create subscriptions table
CREATE TABLE payment.subscriptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    stripe_subscription_id VARCHAR(100) NOT NULL,
    stripe_customer_id VARCHAR(100) NOT NULL,
    stripe_price_id VARCHAR(100) NOT NULL,
    plan VARCHAR(50) NOT NULL,
    status VARCHAR(20) NOT NULL,
    current_period_start TIMESTAMPTZ,
    current_period_end TIMESTAMPTZ,
    cancel_at_period_end BOOLEAN DEFAULT false,
    canceled_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Create unique index on stripe_subscription_id
CREATE UNIQUE INDEX idx_subscriptions_stripe_subscription_id ON payment.subscriptions (stripe_subscription_id);

-- Create indexes
CREATE INDEX idx_subscriptions_user_id ON payment.subscriptions (user_id);
CREATE INDEX idx_subscriptions_stripe_customer_id ON payment.subscriptions (stripe_customer_id);

-- Create payments table
CREATE TABLE payment.payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    stripe_subscription_id VARCHAR(100) NOT NULL,
    stripe_payment_id VARCHAR(100) NOT NULL,
    amount BIGINT NOT NULL,
    currency VARCHAR(10) NOT NULL,
    status VARCHAR(20) NOT NULL,
    description VARCHAR(500),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Create unique index on stripe_payment_id
CREATE UNIQUE INDEX idx_payments_stripe_payment_id ON payment.payments (stripe_payment_id);

-- Create indexes
CREATE INDEX idx_payments_user_id ON payment.payments (user_id);
CREATE INDEX idx_payments_stripe_subscription_id ON payment.payments (stripe_subscription_id);