package models

import (
	"time"
)

type PipelineStatus string
type StepStatus string

const (
	StatusPending  PipelineStatus = "pending"
	StatusRunning  PipelineStatus = "running"
	StatusDone     PipelineStatus = "done"
	StatusFailed   PipelineStatus = "failed"
)

const (
	StepPending  StepStatus = "pending"
	StepRunning  StepStatus = "running"
	StepDone     StepStatus = "done"
	StepFailed   StepStatus = "failed"
)

type Pipeline struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Status    PipelineStatus `json:"status"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type Step struct {
	ID           string     `json:"id"`
	PipelineID   string     `json:"pipeline_id"`
	Name         string     `json:"name"`
	StepOrder    int        `json:"step_order"`
	Status       StepStatus `json:"status"`
	DependsOn    []string   `json:"depends_on"`
	Payload      string     `json:"payload"`
	Result       string     `json:"result"`
	ErrorMessage string     `json:"error_message"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}