CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE users (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email      VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_users_email ON users (email);

COMMENT ON TABLE users IS 'Registered users; used for sign-in and to look up per-provider API keys.';

CREATE TABLE user_provider_keys (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    provider     VARCHAR(64) NOT NULL,
    key_encrypted TEXT NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, provider)
);

CREATE INDEX idx_user_provider_keys_user_provider ON user_provider_keys (user_id, provider);

COMMENT ON TABLE user_provider_keys IS 'Per-user API keys for each provider; encrypt key_encrypted at rest.';
COMMENT ON COLUMN user_provider_keys.provider IS 'Provider slug: openai, anthropic, etc.';

CREATE TABLE model_provider_mapping (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    model_name  VARCHAR(128) NOT NULL UNIQUE,
    provider    VARCHAR(64) NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_model_provider_mapping_model ON model_provider_mapping (model_name);

COMMENT ON TABLE model_provider_mapping IS 'Optional: model name → provider; used by resolver when loading from DB.';

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE PROCEDURE set_updated_at();

CREATE TRIGGER user_provider_keys_updated_at
    BEFORE UPDATE ON user_provider_keys
    FOR EACH ROW EXECUTE PROCEDURE set_updated_at();

CREATE TRIGGER model_provider_mapping_updated_at
    BEFORE UPDATE ON model_provider_mapping
    FOR EACH ROW EXECUTE PROCEDURE set_updated_at();
