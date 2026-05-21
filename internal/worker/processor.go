// picks up jobs and runs them

package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/hibiken/asynq"
	"github.com/priyal276/Agentic-AI-Pipeline-Orchestrator/internal/pipeline"
)

type Processor struct {
	engine *pipeline.Engine
}

func NewProcessor(engine *pipeline.Engine) *Processor {
	return &Processor{engine: engine}
}

func (p *Processor) ProcessTask(ctx context.Context, task *asynq.Task) error {
	if task.Type() != TaskRunPipeline {
		return fmt.Errorf("unknown task type: %s", task.Type())
	}

	var payload PipelinePayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	log.Printf("worker picked up pipeline %s", payload.PipelineID)
	p.engine.Run(payload.PipelineID)
	return nil
}