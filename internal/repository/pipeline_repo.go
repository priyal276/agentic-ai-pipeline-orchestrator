package repository

import (
	"database/sql"
	"time"

	"github.com/lib/pq"
	"github.com/priyal276/Agentic-AI-Pipeline-Orchestrator/internal/models"
)

type PipelineRepo struct {
	db *sql.DB
}

func NewPipelineRepo(db *sql.DB) *PipelineRepo {
	return &PipelineRepo{db: db}
}

func (r *PipelineRepo) Create(name string) (*models.Pipeline, error) {
	p := &models.Pipeline{}
	query := `
		INSERT INTO pipelines (name, status, created_at, updated_at)
		VALUES ($1, 'pending', NOW(), NOW())
		RETURNING id, name, status, created_at, updated_at`
	err := r.db.QueryRow(query, name).Scan(
		&p.ID, &p.Name, &p.Status, &p.CreatedAt, &p.UpdatedAt,
	)
	return p, err
}

func (r *PipelineRepo) GetByID(id string) (*models.Pipeline, error) {
	p := &models.Pipeline{}
	query := `SELECT id, name, status, created_at, updated_at FROM pipelines WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(
		&p.ID, &p.Name, &p.Status, &p.CreatedAt, &p.UpdatedAt,
	)
	return p, err
}

func (r *PipelineRepo) UpdateStatus(id string, status models.PipelineStatus) error {
	query := `UPDATE pipelines SET status = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.Exec(query, status, time.Now(), id)
	return err
}

func (r *PipelineRepo) CreateStep(s *models.Step) (*models.Step, error) {
	result := &models.Step{}
	query := `
		INSERT INTO steps (pipeline_id, name, step_order, status, depends_on, payload, created_at, updated_at)
		VALUES ($1, $2, $3, 'pending', $4, $5, NOW(), NOW())
		RETURNING id, pipeline_id, name, step_order, status, depends_on, payload, result, error_message, created_at, updated_at`
	err := r.db.QueryRow(query, s.PipelineID, s.Name, s.StepOrder, pq.Array(s.DependsOn), s.Payload).Scan(
		&result.ID, &result.PipelineID, &result.Name, &result.StepOrder,
		&result.Status, pq.Array(&result.DependsOn), &result.Payload, &result.Result,
		&result.ErrorMessage, &result.CreatedAt, &result.UpdatedAt,
	)
	return result, err
}

func (r *PipelineRepo) GetSteps(pipelineID string) ([]models.Step, error) {
	query := `SELECT id, pipeline_id, name, step_order, status, depends_on, payload, result, error_message, created_at, updated_at
		FROM steps WHERE pipeline_id = $1 ORDER BY step_order ASC`
	rows, err := r.db.Query(query, pipelineID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var steps []models.Step
	for rows.Next() {
		var s models.Step
		err := rows.Scan(
			&s.ID, &s.PipelineID, &s.Name, &s.StepOrder,
			&s.Status, pq.Array(&s.DependsOn), &s.Payload, &s.Result,
			&s.ErrorMessage, &s.CreatedAt, &s.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		steps = append(steps, s)
	}
	return steps, nil
}

func (r *PipelineRepo) UpdateStep(id string, status models.StepStatus, result string, errMsg string) error {
	query := `UPDATE steps SET status = $1, result = $2, error_message = $3, updated_at = $4 WHERE id = $5`
	_, err := r.db.Exec(query, status, result, errMsg, time.Now(), id)
	return err
}

func (r *PipelineRepo) GetAll() ([]models.Pipeline, error) {
	query := `SELECT id, name, status, created_at, updated_at FROM pipelines ORDER BY created_at DESC`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var pipelines []models.Pipeline
	for rows.Next() {
		var p models.Pipeline
		err := rows.Scan(&p.ID, &p.Name, &p.Status, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, err
		}
		pipelines = append(pipelines, p)
	}
	return pipelines, nil
}