package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/priyal276/Agentic-AI-Pipeline-Orchestrator/internal/models"
	"github.com/priyal276/Agentic-AI-Pipeline-Orchestrator/internal/pipeline"
	"github.com/priyal276/Agentic-AI-Pipeline-Orchestrator/internal/repository"
)

type Handler struct {
	repo   *repository.PipelineRepo
	engine *pipeline.Engine
}

func NewHandler(repo *repository.PipelineRepo, engine *pipeline.Engine) *Handler {
	return &Handler{repo: repo, engine: engine}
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

	go h.engine.Run(p.ID)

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