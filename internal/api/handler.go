package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
	"github.com/priyal276/Agentic-AI-Pipeline-Orchestrator/internal/models"
	"github.com/priyal276/Agentic-AI-Pipeline-Orchestrator/internal/pipeline"
	"github.com/priyal276/Agentic-AI-Pipeline-Orchestrator/internal/repository"
	"github.com/priyal276/Agentic-AI-Pipeline-Orchestrator/internal/worker"
)

type Handler struct {
	repo   *repository.PipelineRepo
	engine *pipeline.Engine
	client *asynq.Client
}

func NewHandler(repo *repository.PipelineRepo, engine *pipeline.Engine, client *asynq.Client) *Handler {
	return &Handler{repo: repo, engine: engine, client : client}
}

func (h *Handler) CreatePipeline(c *gin.Context) {
	var body struct {
		Name  string        `json:"name"`
		Steps []models.Step `json:"steps"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p, err := h.repo.Create(body.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	for _, s := range body.Steps {
    if s.DependsOn == nil {
        s.DependsOn = []string{}
    }
		s.PipelineID = p.ID
		_, err := h.repo.CreateStep(&s)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	if err := worker.Enqueue(h.client, p.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to enqueue pipeline"})
		return
	}

	c.JSON(http.StatusCreated, p)
}

func (h *Handler) GetPipeline(c *gin.Context) {
	id := c.Param("id")

	p, err := h.repo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "pipeline not found"})
		return
	}

	steps, err := h.repo.GetSteps(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"pipeline": p,
		"steps":    steps,
	})
}

func (h *Handler) GetAllPipelines(c *gin.Context) {
	pipelines, err := h.repo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"pipelines": pipelines})
}