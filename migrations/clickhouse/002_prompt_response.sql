ALTER TABLE open_governor.agent_requests ADD COLUMN IF NOT EXISTS prompt_text String DEFAULT '';
ALTER TABLE open_governor.agent_requests ADD COLUMN IF NOT EXISTS response_text String DEFAULT '';
