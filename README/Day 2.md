Agentic AI Pipeline Orchestrator — Day 2
From Database Migrations to Working REST API

What Was Built
By end of Day 2:
* PostgreSQL connected
* SQL migrations running
* Repository layer completed
* DAG engine working
* REST API working
* Pipelines executing in order
* Results stored in DB
* Code pushed to GitHub

Starting State
Already completed from Day 1:
* Go module
* Folder structure
* Docker setup
* Dependencies
* Models
* SQL migration files
Nothing was connected yet.

1. Start Docker
Docker must be started manually on macOS.
- Open Docker
- Verify Containers
docker ps
- If containers are stopped:
docker compose up -d


2. Run SQL Migrations
Execute migration file inside PostgreSQL container:
docker exec -i pipeline_postgres \
psql -U pipeline_user -d pipeline_db \
< ./db/migrations/001_create_pipelines.up.sql

Expected Output
CREATE EXTENSION
CREATE TABLE
CREATE TABLE
CREATE INDEX
CREATE INDEX

Verify Tables
docker exec -i pipeline_postgres \
psql -U pipeline_user -d pipeline_db -c "\dt"
Expected:
pipelines
steps


3. Repository Layer
Purpose:
* all SQL queries live here
* only DB communication layer

Create Files
touch internal/repository/db.go
touch internal/repository/pipeline_repo.go

db.go
Purpose:
* connects Go app to PostgreSQL
Key Logic
sql.Open(...)
db.Ping()
If DB unreachable:
log.Fatal(...)

pipeline_repo.go
Contains:
* Create pipeline
* Get pipeline
* Update pipeline status
* Create steps
* Fetch steps
* Update step status

Important Concept — pq.Array()
PostgreSQL:
TEXT[]
Go:
[]string
Need conversion wrapper:
Write
pq.Array(s.DependsOn)
Read
pq.Array(&s.DependsOn)
Without this:
* PostgreSQL array conversion fails

4. Pipeline Engine
Core orchestration logic.

Create File
touch internal/pipeline/engine.go

Engine Responsibilities
Flow
1. mark pipeline running
2. fetch all steps
3. check dependencies
4. execute step
5. store result
6. continue next step
7. mark pipeline done

Dependency Check
Function:
depsReady(...)
Purpose:
* ensure dependent steps finished first

Step Execution
Temporary implementation:
return "result from " + step.Name, nil
Real AI execution comes later.

DAG Logic
Example:
search → summarize
summarize only runs if search completed.

5. API Handlers

Create File
touch internal/api/handler.go

Endpoints
Method	  Route	          Purpose
POST	    /pipelines    	Create pipeline
GET	      /pipelines/:id	Fetch status/results

CreatePipeline()
Responsibilities:
1. parse JSON
2. create pipeline
3. create steps
4. start engine
5. return response

Important Concept — Goroutine
go h.engine.Run(p.ID)
Meaning:
* run pipeline in background
* API responds immediately
* execution continues asynchronously
Without go:
* HTTP request blocks until pipeline finishes

6. Main Entry Point

Create File
touch cmd/server/main.go

main.go Responsibilities
Loads:
* DB config
* repository
* engine
* handlers
Starts:
* Gin router
* HTTP server

Routes
r.POST("/pipelines", h.CreatePipeline)
r.GET("/pipelines/:id", h.GetPipeline)

7. Run Server
go run cmd/server/main.go

Expected Output
database connected
server running on :8080
Listening and serving HTTP on :8080


8. Test API
Open second terminal tab.

Create Pipeline
curl -X POST http://localhost:8080/pipelines \
-H "Content-Type: application/json" \
-d '{
  "name": "test-pipeline",
  "steps": [
    {
      "name": "search",
      "step_order": 1,
      "payload": "search for AI news"
    },
    {
      "name": "summarize",
      "step_order": 2,
      "payload": "summarize results"
    }
  ]
}'

Expected Response
{
  "id": "...",
  "name": "test-pipeline",
  "status": "pending"
}

Fetch Pipeline
curl http://localhost:8080/pipelines/PIPELINE_ID

Expected Result
{
  "pipeline": {
    "status": "done"
  },
  "steps": [
    {
      "name": "search",
      "status": "done"
    },
    {
      "name": "summarize",
      "status": "done"
    }
  ]
}

What Happened Internally
1. API received request
2. pipeline row inserted
3. step rows inserted
4. goroutine started
5. engine executed steps
6. results stored
7. pipeline marked done

9. Push to GitHub
Stop server:
Ctrl + C

Push Code
git add .
git commit -m "feat: initial pipeline orchestrator implementation"
git push origin main

Git Identity Fix
git config --global user.name "Your Name"
git config --global user.email "your@email.com"

Important Concepts
Concept	      	         Meaning
docker exec	  	         Run command inside container
pq.Array()	  	         Convert Go slice ↔ PostgreSQL array
go func()	     	         Background goroutine
\dt	            	       List PostgreSQL tables
lsof -ti :8080		       Find process using port
git add/commit/push	     Push code to GitHub
