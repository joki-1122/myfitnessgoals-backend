-- Fix message notification to only notify the receiver, not the sender
-- The sender already knows what they sent and doesn't need an SSE notification

CREATE OR REPLACE FUNCTION notify_new_message() RETURNS TRIGGER AS $$
BEGIN
    -- Only notify receiver (replace dashes in UUID with underscores)
    PERFORM pg_notify(
        'new_message_' || replace(NEW.receiver_id::TEXT, '-', '_'),
        row_to_json(NEW)::TEXT
    );

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
