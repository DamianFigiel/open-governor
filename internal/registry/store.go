package registry

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/open-governor/open-governor/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type Store interface {
	ListAgents(ctx context.Context) ([]*models.Agent, error)
	GetAgent(ctx context.Context, id uuid.UUID) (*models.Agent, error)
	CreateAgent(ctx context.Context, agent *models.Agent) error
	UpdateAgent(ctx context.Context, agent *models.Agent) error
	DeleteAgent(ctx context.Context, id uuid.UUID) error
	ListVersions(ctx context.Context, agentID uuid.UUID) ([]*models.AgentVersion, error)
	CreateVersion(ctx context.Context, version *models.AgentVersion) error
}

type MemoryStore struct {
	agents   map[uuid.UUID]*models.Agent
	versions map[uuid.UUID][]*models.AgentVersion
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		agents:   make(map[uuid.UUID]*models.Agent),
		versions: make(map[uuid.UUID][]*models.AgentVersion),
	}
}

func (s *MemoryStore) ListAgents(_ context.Context) ([]*models.Agent, error) {
	agents := make([]*models.Agent, 0, len(s.agents))
	for _, a := range s.agents {
		agents = append(agents, a)
	}
	return agents, nil
}

func (s *MemoryStore) GetAgent(_ context.Context, id uuid.UUID) (*models.Agent, error) {
	a, ok := s.agents[id]
	if !ok {
		return nil, fmt.Errorf("agent not found")
	}
	return a, nil
}

func (s *MemoryStore) CreateAgent(_ context.Context, agent *models.Agent) error {
	s.agents[agent.ID] = agent
	return nil
}

func (s *MemoryStore) UpdateAgent(_ context.Context, agent *models.Agent) error {
	s.agents[agent.ID] = agent
	return nil
}

func (s *MemoryStore) DeleteAgent(_ context.Context, id uuid.UUID) error {
	delete(s.agents, id)
	delete(s.versions, id)
	return nil
}

func (s *MemoryStore) ListVersions(_ context.Context, agentID uuid.UUID) ([]*models.AgentVersion, error) {
	v, ok := s.versions[agentID]
	if !ok {
		return nil, fmt.Errorf("agent not found")
	}
	return v, nil
}

func (s *MemoryStore) CreateVersion(_ context.Context, version *models.AgentVersion) error {
	s.versions[version.AgentID] = append(s.versions[version.AgentID], version)
	return nil
}

type PostgresStore struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewPostgresStore(pool *pgxpool.Pool, logger *zap.Logger) *PostgresStore {
	return &PostgresStore{pool: pool, logger: logger}
}

func (s *PostgresStore) ListAgents(ctx context.Context) ([]*models.Agent, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, name, version, team_id, project_id, model_provider, model_name,
		 risk_score, status, config_json, created_at, updated_at
		 FROM agents ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var agents []*models.Agent
	for rows.Next() {
		a := &models.Agent{}
		if err := rows.Scan(&a.ID, &a.Name, &a.Version, &a.TeamID, &a.ProjectID,
			&a.ModelProvider, &a.ModelName, &a.RiskScore, &a.Status, &a.ConfigJSON,
			&a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		agents = append(agents, a)
	}
	return agents, nil
}

func (s *PostgresStore) GetAgent(ctx context.Context, id uuid.UUID) (*models.Agent, error) {
	a := &models.Agent{}
	err := s.pool.QueryRow(ctx,
		`SELECT id, name, version, team_id, project_id, model_provider, model_name,
		 risk_score, status, config_json, created_at, updated_at
		 FROM agents WHERE id = $1`, id).
		Scan(&a.ID, &a.Name, &a.Version, &a.TeamID, &a.ProjectID,
			&a.ModelProvider, &a.ModelName, &a.RiskScore, &a.Status, &a.ConfigJSON,
			&a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (s *PostgresStore) CreateAgent(ctx context.Context, agent *models.Agent) error {
	configJSON := agent.ConfigJSON
	if configJSON == nil {
		configJSON = json.RawMessage("{}")
	}
	_, err := s.pool.Exec(ctx,
		`INSERT INTO agents (id, name, version, team_id, project_id, model_provider, model_name,
		 risk_score, status, config_json, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		agent.ID, agent.Name, agent.Version, agent.TeamID, agent.ProjectID,
		agent.ModelProvider, agent.ModelName, agent.RiskScore, agent.Status,
		configJSON, agent.CreatedAt, agent.UpdatedAt)
	return err
}

func (s *PostgresStore) UpdateAgent(ctx context.Context, agent *models.Agent) error {
	configJSON := agent.ConfigJSON
	if configJSON == nil {
		configJSON = json.RawMessage("{}")
	}
	_, err := s.pool.Exec(ctx,
		`UPDATE agents SET name=$2, version=$3, model_provider=$4, model_name=$5,
		 risk_score=$6, status=$7, config_json=$8, updated_at=$9
		 WHERE id=$1`,
		agent.ID, agent.Name, agent.Version, agent.ModelProvider, agent.ModelName,
		agent.RiskScore, agent.Status, configJSON, time.Now())
	return err
}

func (s *PostgresStore) DeleteAgent(ctx context.Context, id uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM agents WHERE id=$1`, id)
	return err
}

func (s *PostgresStore) ListVersions(ctx context.Context, agentID uuid.UUID) ([]*models.AgentVersion, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, agent_id, version_tag, model_config, prompt_template_hash,
		 behavioral_score, deployed_at, rolled_back_at
		 FROM agent_versions WHERE agent_id=$1 ORDER BY deployed_at`, agentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var versions []*models.AgentVersion
	for rows.Next() {
		v := &models.AgentVersion{}
		if err := rows.Scan(&v.ID, &v.AgentID, &v.VersionTag, &v.ModelConfig,
			&v.PromptTemplateHash, &v.BehavioralScore, &v.DeployedAt, &v.RolledBackAt); err != nil {
			return nil, err
		}
		versions = append(versions, v)
	}
	return versions, nil
}

func (s *PostgresStore) CreateVersion(ctx context.Context, version *models.AgentVersion) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO agent_versions (id, agent_id, version_tag, model_config,
		 prompt_template_hash, behavioral_score, deployed_at, rolled_back_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		version.ID, version.AgentID, version.VersionTag, version.ModelConfig,
		version.PromptTemplateHash, version.BehavioralScore, version.DeployedAt,
		version.RolledBackAt)
	return err
}
