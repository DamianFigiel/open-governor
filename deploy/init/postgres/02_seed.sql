INSERT INTO teams (id, name, org_id)
VALUES ('00000000-0000-0000-0000-000000000001', 'Default Team', '00000000-0000-0000-0000-000000000001')
ON CONFLICT (id) DO NOTHING;

INSERT INTO projects (id, name, team_id)
VALUES ('00000000-0000-0000-0000-000000000001', 'Default Project', '00000000-0000-0000-0000-000000000001')
ON CONFLICT (id) DO NOTHING;

INSERT INTO policies (name, rego_content, scope, priority, enabled) VALUES
('SQL Injection Prevention',
 E'package governor.sql_injection\ndefault allow = true\ndeny[msg] { contains(input.body, "DROP TABLE"); msg := "dangerous SQL pattern detected: (?i)\\\\bDROP\\\\s+(TABLE|DATABASE|INDEX|VIEW)\\\\b" }\ndeny[msg] { contains(input.body, "DROP DATABASE"); msg := "dangerous SQL pattern detected: (?i)\\\\bDROP\\\\s+(TABLE|DATABASE|INDEX|VIEW)\\\\b" }',
 'global', 100, true),
('PII Detection',
 E'package governor.pii\ndefault allow = true\ndeny[msg] { re_match(`\\\\d{3}-\\\\d{2}-\\\\d{4}`, input.body); msg := "SSN pattern detected" }',
 'global', 90, true),
('Rate Limiting',
 E'package governor.rate_limit\ndefault allow = true\ndeny[msg] { input.requests_last_hour > 1000; msg := "rate limit exceeded" }',
 'global', 80, true);
