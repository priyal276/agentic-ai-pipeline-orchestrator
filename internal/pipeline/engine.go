package pipeline

import (
	"log"

	"github.com/priyal276/Agentic-AI-Pipeline-Orchestrator/internal/models"
	"github.com/priyal276/Agentic-AI-Pipeline-Orchestrator/internal/repository"
)

type Engine struct {
	repo *repository.PipelineRepo
}

func NewEngine(repo *repository.PipelineRepo) *Engine {
	return &Engine{repo: repo}
}

func (e *Engine) Run(pipelineID string) {
	log.Printf("starting pipeline %s", pipelineID)

	err := e.repo.UpdateStatus(pipelineID, models.StatusRunning)
	if err != nil {
		log.Printf("failed to update pipeline status: %v", err)
		return
	}

	steps, err := e.repo.GetSteps(pipelineID)
	if err != nil {
		log.Printf("failed to get steps: %v", err)
		e.repo.UpdateStatus(pipelineID, models.StatusFailed)
		return
	}

	completed := map[string]bool{}

	for _, step := range steps {
		if !e.depsReady(step, completed) {
			log.Printf("step %s blocked — dependencies not met", step.Name)
			e.repo.UpdateStep(step.ID, models.StepFailed, "", "dependencies not met")
			e.repo.UpdateStatus(pipelineID, models.StatusFailed)
			return
		}

		log.Printf("running step %s", step.Name)
		e.repo.UpdateStep(step.ID, models.StepRunning, "", "")

		result, err := runStep(step)
		if err != nil {
			log.Printf("step %s failed: %v", step.Name, err)
			e.repo.UpdateStep(step.ID, models.StepFailed, "", err.Error())
			e.repo.UpdateStatus(pipelineID, models.StatusFailed)
			return
		}

		e.repo.UpdateStep(step.ID, models.StepDone, result, "")
		completed[step.ID] = true
		log.Printf("step %s done", step.Name)
	}

	e.repo.UpdateStatus(pipelineID, models.StatusDone)
	log.Printf("pipeline %s completed", pipelineID)
}

func (e *Engine) depsReady(step models.Step, completed map[string]bool) bool {
	for _, dep := range step.DependsOn {
		if !completed[dep] {
			return false
		}
	}
	return true
}

func runStep(step models.Step) (string, error) {
	log.Printf("executing step payload: %s", step.Payload)
	return "result from " + step.Name, nil
}