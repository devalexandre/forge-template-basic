CREATE TABLE IF NOT EXISTS users (
    id            BIGSERIAL PRIMARY KEY,
    name          VARCHAR(255) NOT NULL,
    email         VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role          VARCHAR(50) NOT NULL DEFAULT 'author',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Seed admin user (password: changeme)
INSERT INTO users (name, email, password_hash, role)
VALUES ('Admin', 'admin@blog.local',
        '$2a$12$cj0RNP9vZhKj9SInfrMQ1uXdS2ovWbSQel2LsL2zwLPCRusxXx7YW',
        'admin')
ON CONFLICT (email) DO NOTHING;
