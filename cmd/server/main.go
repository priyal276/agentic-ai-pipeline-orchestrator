package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/priyal276/Agentic-AI-Pipeline-Orchestrator/internal/api"
	"github.com/priyal276/Agentic-AI-Pipeline-Orchestrator/internal/pipeline"
	"github.com/priyal276/Agentic-AI-Pipeline-Orchestrator/internal/repository"
)

func main() {
	host     := getEnv("DB_HOST", "localhost")
	port     := getEnv("DB_PORT", "5432")
	user     := getEnv("DB_USER", "pipeline_user")
	password := getEnv("DB_PASSWORD", "pipeline_pass")
	dbname   := getEnv("DB_NAME", "pipeline_db")

	db := repository.Connect(host, port, user, password, dbname)
	defer db.Close()

	repo   := repository.NewPipelineRepo(db)
	engine := pipeline.NewEngine(repo)
	h      := api.NewHandler(repo, engine)

	r := gin.Default()

	r.POST("/pipelines", h.CreatePipeline)
	r.GET("/pipelines/:id", h.GetPipeline)

	log.Println("server running on :8080")
	r.Run(":8080")
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}