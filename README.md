AGENTIC AI PIPELINE ORCHESTRATOR helps in replacing manual coordination + repetitive decision-making with an automated system that can plan, execute, and adapt tasks.
there is an another file called readme where ive done all documentations day-wise;)

# Agentic AI Pipeline Orchestrator

A distributed backend system built in Go that orchestrates multi-step AI tasks in order. Designed to solve the problem of managing long-running AI workflows where each step depends on the previous one completing successfully.

## The Problem

When building AI applications, tasks like "search → summarize → store" must run in a specific order. If step 2 starts before step 1 finishes, the output is wrong. If the server crashes mid-execution, the job is lost. This system solves both problems.

## How It Works

1. Client sends a POST request with a pipeline name and ordered steps
2. Server saves the pipeline and steps to PostgreSQL
3. Job is enqueued into Redis via Asynq
4. Worker picks up the job from Redis and runs the DAG engine
5. Engine checks dependencies for each step before executing
6. All step results and statuses are persisted in PostgreSQL
7. Client can query pipeline status at any time via GET request

## Tech Stack

- **Go** — core language
- **PostgreSQL** — pipeline and step state persistence
- **Redis** — job queue via Asynq
- **Asynq** — Redis-backed distributed task queue
- **Gin** — HTTP web framework
- **Docker** — local development environment

## Project Structure

```text
├── cmd/server                    → main entry point
├── internal/
│   ├── api                       → HTTP handlers
│   ├── pipeline                  → DAG execution engine
│   ├── worker                    → Asynq job enqueuer and processor
│   ├── models                    → data structs
│   └── repository                → PostgreSQL queries
├── db/migrations                 → SQL migration files
├── docker-compose.yml            → PostgreSQL and Redis setup
```

## Running Locally

**Prerequisites:** Go 1.22+, Docker Desktop

**1. Clone the repo**
```bash
git clone https://github.com/priyal276/Agentic-AI-Pipeline-Orchestrator.git
cd Agentic-AI-Pipeline-Orchestrator
```

**2. Start PostgreSQL and Redis**
```bash
docker compose up -d
```

**3. Run database migrations**
```bash
docker exec -i pipeline_postgres psql -U pipeline_user -d pipeline_db < ./db/migrations/001_create_pipelines.up.sql
```

**4. Start the server**
```bash
go run cmd/server/main.go
```

## API Endpoints

### Create a pipeline

GET /pipelines/:id

### List all pipelines

GET /pipelines

## Key Design Decisions

**Why Asynq over raw goroutines?**

A raw goroutine dies with the server process. Asynq persists jobs in Redis so if the server restarts mid-execution, the worker picks the job back up automatically.

**Why PostgreSQL for step state?**

Each step transition (pending → running → done) is written to the database. This gives a full audit trail of every pipeline execution.

**Why a DAG engine?**

Steps have dependencies. The engine checks that all dependencies of a step are completed before executing it. This prevents out-of-order execution.
