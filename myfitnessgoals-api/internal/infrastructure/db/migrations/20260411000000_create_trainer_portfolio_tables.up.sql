-- Trainer portfolio tables for shareable public profile pages

CREATE TABLE trainer_profiles (
    id UUID PRIMARY KEY,
    trainer_id UUID NOT NULL UNIQUE REFERENCES trainers(id),
    slug VARCHAR(100) NOT NULL UNIQUE,
    headline VARCHAR(150) DEFAULT '',
    bio TEXT DEFAULT '',
    phone VARCHAR(20) DEFAULT '',
    location_city VARCHAR(100) DEFAULT '',
    location_country VARCHAR(2) DEFAULT '',
    years_of_experience INT DEFAULT 0,
    certifications TEXT[] DEFAULT '{}',
    languages TEXT[] DEFAULT '{}',
    website_url VARCHAR(500) DEFAULT '',
    accepting_clients BOOLEAN NOT NULL DEFAULT true,
    price_per_session INT DEFAULT 0,
    price_currency VARCHAR(3) NOT NULL DEFAULT 'EUR',
    session_duration_minutes INT DEFAULT 0,
    is_published BOOLEAN NOT NULL DEFAULT false,
    is_featured BOOLEAN NOT NULL DEFAULT false,
    is_verified BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP
);

CREATE INDEX idx_trainer_profiles_published ON trainer_profiles (is_published, deleted_at) WHERE deleted_at IS NULL;
CREATE INDEX idx_trainer_profiles_trainer ON trainer_profiles (trainer_id) WHERE deleted_at IS NULL;

CREATE TABLE trainer_social_links (
    id UUID PRIMARY KEY,
    trainer_id UUID NOT NULL REFERENCES trainers(id),
    platform VARCHAR(30) NOT NULL,
    url VARCHAR(500) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP
);

CREATE UNIQUE INDEX idx_trainer_social_links_unique_platform ON trainer_social_links (trainer_id, platform) WHERE deleted_at IS NULL;
CREATE INDEX idx_trainer_social_links_trainer ON trainer_social_links (trainer_id, deleted_at);

CREATE TABLE trainer_tags (
    id UUID PRIMARY KEY,
    slug VARCHAR(50) NOT NULL UNIQUE,
    name_en VARCHAR(100) NOT NULL,
    name_hr VARCHAR(100) NOT NULL,
    category VARCHAR(50) NOT NULL,
    icon VARCHAR(50) DEFAULT '',
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP
);

CREATE TABLE trainer_tag_assignments (
    trainer_id UUID NOT NULL REFERENCES trainers(id),
    tag_id UUID NOT NULL REFERENCES trainer_tags(id),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    PRIMARY KEY (trainer_id, tag_id)
);

CREATE TABLE trainer_gallery_assets (
    id UUID PRIMARY KEY,
    trainer_id UUID NOT NULL REFERENCES trainers(id),
    url VARCHAR(500) NOT NULL,
    type VARCHAR(10) NOT NULL DEFAULT 'image',
    sort_order INT NOT NULL DEFAULT 0,
    caption VARCHAR(200) DEFAULT '',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP
);

CREATE INDEX idx_trainer_gallery_assets_trainer ON trainer_gallery_assets (trainer_id, sort_order, deleted_at);

CREATE TABLE trainer_testimonials (
    id UUID PRIMARY KEY,
    trainer_id UUID NOT NULL REFERENCES trainers(id),
    client_name VARCHAR(100) NOT NULL,
    quote TEXT NOT NULL,
    photo_url VARCHAR(500) DEFAULT '',
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP
);

CREATE INDEX idx_trainer_testimonials_trainer ON trainer_testimonials (trainer_id, sort_order, deleted_at);

CREATE TABLE profile_views (
    id UUID PRIMARY KEY,
    trainer_id UUID NOT NULL REFERENCES trainers(id),
    viewed_at TIMESTAMP NOT NULL DEFAULT NOW(),
    utm_source VARCHAR(100) DEFAULT '',
    utm_medium VARCHAR(100) DEFAULT '',
    utm_campaign VARCHAR(100) DEFAULT ''
);

CREATE INDEX idx_profile_views_trainer_date ON profile_views (trainer_id, viewed_at);

CREATE TABLE trainer_slug_history (
    id UUID PRIMARY KEY,
    trainer_id UUID NOT NULL REFERENCES trainers(id),
    old_slug VARCHAR(100) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_trainer_slug_history_slug ON trainer_slug_history (old_slug);
