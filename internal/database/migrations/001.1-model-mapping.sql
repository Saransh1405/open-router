INSERT INTO model_provider_mapping (model_name, provider) VALUES
('gpt-4o', 'openai'),
('gpt-4o-mini', 'openai'),
('gpt-4-turbo', 'openai'),
('gpt-4', 'openai'),
('gpt-3.5-turbo', 'openai'),

-- Anthropic Models
('claude-3-5-sonnet', 'anthropic'),
('claude-3-opus', 'anthropic'),
('claude-3-sonnet', 'anthropic'),
('claude-3-haiku', 'anthropic'),

-- Google Models (Gemini)
('gemini-1.5-pro', 'google'),
('gemini-1.5-flash', 'google'),
('gemini-pro', 'google')
ON CONFLICT (model_name) DO NOTHING;

COMMENT ON TABLE model_provider_mapping IS 'Initial seed data for model to provider routing.';