// pushes jobs into Redis

package worker

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
)

const TaskRunPipeline = "pipeline:run"

type PipelinePayload struct {
	PipelineID string `json:"pipeline_id"`
}

func NewPipelineTask(pipelineID string) (*asynq.Task, error) {
	payload, err := json.Marshal(PipelinePayload{PipelineID: pipelineID})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}
	return asynq.NewTask(TaskRunPipeline, payload), nil
}

func Enqueue(client *asynq.Client, pipelineID string) error {
	task, err := NewPipelineTask(pipelineID)
	if err != nil {
		return err
	}
	_, err = client.EnqueueContext(context.Background(), task,
		asynq.MaxRetry(3),
		asynq.Timeout(30),
	)
	return err
}