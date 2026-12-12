-- +migrate Up
-- Initial schema migration

CREATE TABLE public.accounts (
    id uuid NOT NULL,
    email varchar(100) NOT NULL,
    is_email_confirmed boolean,
    password_hash text NOT NULL,
    created_at timestamptz,
    updated_at timestamptz,
    type varchar(10),
    deleted_at timestamptz,
    fcm_token varchar(255),
    fcm_token_time timestamptz,
    PRIMARY KEY (id)
);

CREATE UNIQUE INDEX idx_accounts_email ON public.accounts (email);
CREATE INDEX idx_accounts_deleted_at ON public.accounts (deleted_at);


CREATE TABLE public.trainers (
    id uuid NOT NULL,
    first_name varchar(50) NOT NULL,
    last_name varchar(50) NOT NULL,
    sex varchar(5) NOT NULL,
    date_of_birth timestamptz,
    created_at timestamptz,
    updated_at timestamptz,
    deleted_at timestamptz,
    PRIMARY KEY (id)
);

CREATE INDEX idx_updated_deleted ON public.trainers (updated_at, deleted_at);


CREATE TABLE public.clients (
    id uuid NOT NULL,
    first_name varchar(50) NOT NULL,
    last_name varchar(50) NOT NULL,
    sex varchar(5) NOT NULL,
    weight_in_grams bigint,
    height_in_millimeters bigint,
    date_of_birth timestamptz,
    created_at timestamptz,
    updated_at timestamptz,
    deleted_at timestamptz,
    PRIMARY KEY (id)
);


CREATE TABLE public.chats (
    id uuid NOT NULL,
    client_id uuid,
    trainer_id uuid,
    created_at timestamptz,
    updated_at timestamptz,
    deleted_at timestamptz,
    is_disabled boolean,
    PRIMARY KEY (id),
    CONSTRAINT fk_chats_client FOREIGN KEY (client_id) REFERENCES public.clients(id),
    CONSTRAINT fk_chats_trainer FOREIGN KEY (trainer_id) REFERENCES public.trainers(id)
);

CREATE UNIQUE INDEX idx_client_trainer ON public.chats (client_id, trainer_id);


CREATE TABLE public.messages (
    id uuid NOT NULL,
    chat_id uuid NOT NULL,
    sender_id uuid,
    receiver_id uuid,
    text text,
    created_at timestamptz,
    updated_at timestamptz,
    deleted_at timestamptz,
    PRIMARY KEY (id),
    CONSTRAINT fk_messages_chat FOREIGN KEY (chat_id) REFERENCES public.chats(id)
);

CREATE INDEX idx_chat_id ON public.messages (chat_id);


CREATE TABLE public.exercise_templates (
    id uuid NOT NULL,
    name varchar(50) NOT NULL,
    description varchar(500) NOT NULL,
    link varchar(255) NOT NULL,
    primary_muscle_group varchar(50) NOT NULL,
    secondary_muscle_group varchar(50),
    equipment varchar(50) NOT NULL,
    created_at timestamptz,
    updated_at timestamptz,
    deleted_at timestamptz,
    PRIMARY KEY (id)
);


CREATE TABLE public.training_contracts (
    id uuid NOT NULL,
    client_id uuid NOT NULL,
    trainer_id uuid NOT NULL,
    start_date timestamptz NOT NULL,
    end_date timestamptz,
    contract_status varchar(20),
    created_at timestamptz,
    updated_at timestamptz,
    deleted_at timestamptz,
    PRIMARY KEY (id),
    CONSTRAINT fk_training_contracts_client FOREIGN KEY (client_id) REFERENCES public.clients(id),
    CONSTRAINT fk_training_contracts_trainer FOREIGN KEY (trainer_id) REFERENCES public.trainers(id)
);

CREATE INDEX idx_client_updated_deleted ON public.training_contracts (client_id, updated_at, deleted_at);
CREATE INDEX idx_trainer_updated_deleted ON public.training_contracts (trainer_id, updated_at, deleted_at);

-- Create function to notify sender and receiver of a new message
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

-- Create trigger that calls the above function on new message insert
CREATE TRIGGER new_message_trigger
AFTER INSERT ON messages
FOR EACH ROW EXECUTE FUNCTION notify_new_message();
