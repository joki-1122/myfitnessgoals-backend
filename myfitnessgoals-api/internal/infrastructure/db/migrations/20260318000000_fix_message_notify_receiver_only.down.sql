-- Revert to original behavior: notify both sender and receiver

CREATE OR REPLACE FUNCTION notify_new_message() RETURNS TRIGGER AS $$
BEGIN
    -- Notify receiver (replace dashes in UUID with underscores)
    PERFORM pg_notify(
        'new_message_' || replace(NEW.receiver_id::TEXT, '-', '_'),
        row_to_json(NEW)::TEXT
    );

    -- Notify sender (replace dashes in UUID with underscores)
    PERFORM pg_notify(
        'new_message_' || replace(NEW.sender_id::TEXT, '-', '_'),
        row_to_json(NEW)::TEXT
    );

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
