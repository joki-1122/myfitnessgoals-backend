CREATE TABLE message_assets (
    id UUID PRIMARY KEY NOT NULL,
    message_id UUID NOT NULL,
    url VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT fk_message FOREIGN KEY (message_id) REFERENCES messages(id) ON DELETE CASCADE
);

CREATE INDEX idx_message_id ON message_assets (message_id);
