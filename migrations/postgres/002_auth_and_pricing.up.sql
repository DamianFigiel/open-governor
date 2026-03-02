ALTER TABLE teams ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW();
ALTER TABLE projects ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW();

ALTER TABLE kill_switch_rules ADD COLUMN IF NOT EXISTS name VARCHAR(255) NOT NULL DEFAULT '';

ALTER TABLE policies ADD COLUMN IF NOT EXISTS scope_id UUID;
ALTER TABLE policies DROP CONSTRAINT IF EXISTS policies_scope_check;
ALTER TABLE policies ADD CONSTRAINT policies_scope_check CHECK (scope IN ('global', 'team', 'project', 'agent'));

CREATE TABLE IF NOT EXISTS api_keys (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    key_hash VARCHAR(64) NOT NULL,
    key_prefix VARCHAR(12) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    expires_at TIMESTAMP WITH TIME ZONE,
    revoked BOOLEAN DEFAULT false
);

CREATE TABLE IF NOT EXISTS model_pricing (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    provider VARCHAR(50) NOT NULL,
    model VARCHAR(100) NOT NULL,
    input_cost_per_token DECIMAL(20, 12) NOT NULL,
    output_cost_per_token DECIMAL(20, 12) NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(provider, model)
);

ALTER TABLE agents ADD COLUMN IF NOT EXISTS token_hash VARCHAR(64) DEFAULT '';
