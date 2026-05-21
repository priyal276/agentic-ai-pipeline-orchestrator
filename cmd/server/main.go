package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
	"github.com/priyal276/Agentic-AI-Pipeline-Orchestrator/internal/api"
	"github.com/priyal276/Agentic-AI-Pipeline-Orchestrator/internal/pipeline"
	"github.com/priyal276/Agentic-AI-Pipeline-Orchestrator/internal/repository"
	"github.com/priyal276/Agentic-AI-Pipeline-Orchestrator/internal/worker"
	)
	
func main() {
	host     := getEnv("DB_HOST", "localhost")
	port     := getEnv("DB_PORT", "5432")
	user     := getEnv("DB_USER", "pipeline_user")
	password := getEnv("DB_PASSWORD", "pipeline_pass")
	dbname   := getEnv("DB_NAME", "pipeline_db")
    redisAddr := getEnv("REDIS_ADDR", "localhost:6379")

	db := repository.Connect(host, port, user, password, dbname)
	defer db.Close()

	repo      := repository.NewPipelineRepo(db)
	engine    := pipeline.NewEngine(repo)
	processor := worker.NewProcessor(engine)

	redisOpt  := asynq.RedisClientOpt{Addr: redisAddr}
	client    := asynq.NewClient(redisOpt)
	defer client.Close()

	srv := asynq.NewServer(redisOpt, asynq.Config{
		Concurrency: 5,
	})

	mux := asynq.NewServeMux()
	mux.HandleFunc(worker.TaskRunPipeline, processor.ProcessTask)

	go func() {
		if err := srv.Run(mux); err != nil {
			log.Fatalf("worker server failed: %v", err)
		}
	}()

	h := api.NewHandler(repo, engine, client)

	r := gin.Default()
	r.POST("/pipelines", h.CreatePipeline)
	r.GET("/pipelines/:id", h.GetPipeline)
	r.GET("/pipelines", h.GetAllPipelines)
	log.Println("server running on :8080")
	r.Run(":8080")
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
