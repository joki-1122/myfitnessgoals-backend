CREATE TABLE admin_actions (
    id UUID PRIMARY KEY,
    admin_email VARCHAR(100) NOT NULL,
    action_type VARCHAR(50) NOT NULL,
    target_id UUID NOT NULL,
    target_type VARCHAR(50) NOT NULL,
    metadata JSONB,
    created_at TIMESTAMP NOT NULL
);

CREATE INDEX idx_admin_actions_created_at ON admin_actions(created_at DESC);
CREATE INDEX idx_admin_actions_admin_email ON admin_actions(admin_email);
CREATE INDEX idx_admin_actions_action_type ON admin_actions(action_type);
