# Agentic AI Pipeline Orchestrator — Day 1

## From Zero to Project Scaffold (macOS)

From Zero to Project Scaffold A backend project in Go that orchestrates AI pipeline tasks — where Step 1 (Search) must finish before Step 2 (Summarize) starts. The system uses PostgreSQL for state, Redis for the job queue, and Gin as the HTTP server. This document covers everything done on Day 1: environment setup, repository creation, project scaffolding, dependency installation, Docker configuration, data models, and SQL migrations.

### Stack

* Go → backend
* PostgreSQL → state storage
* Redis → task queue
* Gin → HTTP server
* Docker → local services

---

# Environment

* OS: macOS
* Shell: zsh
* Initial state: nothing installed

---

# Step 1. Install Homebrew

Homebrew = macOS package manager.

### Install
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

### Add to PATH
echo >> ~/.zprofile
echo 'eval "$(/opt/homebrew/bin/brew shellenv zsh)"' >> ~/.zprofile
eval "$(/opt/homebrew/bin/brew shellenv zsh)"

### Verify
brew --version

### Expected:
Homebrew 5.1.5

---

# Step 2. Install Go

brew install go

### Verify
go version

### Expected:
go version go1.26.2 darwin/arm64
---

# Step 3. Install Docker Desktop

Used for:

* PostgreSQL container
* Redis container

### Install

brew install --cask docker

### Start Docker

* Open Docker from Applications
* Wait for whale icon to stop animating

### Verify
docker --version
docker compose version

### Expected:
Docker version 29.3.1
Docker Compose version v5.1.1

---

# Step 4. Create GitHub Repository

### Repository

* Name: `Agentic-AI-Pipeline-Orchestrator`
* Visibility: Public/Private
* Add README
* .gitignore → Go
---

# Step 5. Clone Repository

GitHub requires PAT (Personal Access Token), not password.

### Generate PAT

GitHub → Settings → Developer settings → Personal access tokens → Generate new token (classic)

### Token Settings

Token Settings
* Note: git-cli
* Expiration: 90 days
* Scope: repo
---

## Clone
git clone https://YOUR_TOKEN@github.com/YOUR_USERNAME/Agentic-AI-Pipeline-Orchestrator.git

## Open Project
cd Agentic-AI-Pipeline-Orchestrator
code .

---

## Important

PAT = password.
If leaked:
1. Delete token immediately
2. Generate new token

---

# Step 6. Initialize Go Module
go mod init github.com/YOUR_USERNAME/Agentic-AI-Pipeline-Orchestrator

Creates:
go.mod

Purpose:
* tracks dependencies
* defines module name

---

# Step7. Create Project Structure

### Create Folders

Create the production project organization hierarchy using a single nested command:
```bash
mkdir -p cmd/server \
  internal/api \
  internal/pipeline \
  internal/worker \
  internal/models \
  internal/repository \
  db/migrations \
  deploy
```

### Verify
ls

### Expected:
cmd  db  deploy  go.mod  internal  README.md

---

# Final Structure

```text
Agentic-AI-Pipeline-Orchestrator/
├── cmd/server            → Engine entry point (main.go location)
├── internal/
│   ├── api               → HTTP routing layer & interface presentation handlers
│   ├── pipeline          → DAG parsing execution scheduler
│   ├── worker            → Asynq consumer background execution loops
│   ├── models            → Shared entity data structs 
│   └── repository        → Persistence layer abstractions (PostgreSQL queries)
├── db/migrations         → Pure raw SQL migration tracking steps
├── deploy                → Deployment runtime configs (Dockerfiles, charts)
└── go.mod                → Dependency tracking manifest
```

### Folder Purpose

| Folder     | Purpose         |
| ---------- | --------------- |
| cmd/server | Entry point     |
| api        | HTTP handlers   |
| pipeline   | DAG execution   |
| worker     | Background jobs |
| models     | Data structs    |
| repository | DB layer        |
| migrations | SQL schema      |
| deploy     | Docker configs  |

---

# Step 8. Install Dependencies

go get github.com/gin-gonic/gin \
  github.com/lib/pq \
  github.com/redis/go-redis/v9 \
  github.com/hibiken/asynq \
  github.com/golang-migrate/migrate/v4

### Dependencies

| Package  | Purpose           |
| -------- | ----------------- |
| gin      | Web framework     |
| pq       | PostgreSQL driver |
| go-redis | Redis client      |
| asynq    | Task queue        |
| migrate  | DB migrations     |

---

# Step 9. Create docker-compose.yml

Without Docker:

* version conflicts
* broken installs
* port issues
* system pollution

Docker solves this using isolated containers.

Example:
* PostgreSQL container
* Redis container

---

Instead of:
docker run postgres
docker run redis

Use one file:

services:
  postgres:
    image: postgres:16
    ports:
      - "5432:5432"

  redis:
    image: redis:7
    ports:
      - "6379:6379"
---

## Start Services
docker compose up -d

### Verify
docker ps

Expected:
* postgres on `5432`
* redis on `6379`

---

# Step 10. Create Data Models

### Create File
touch internal/models/pipeline.go

### Model Structure

type Pipeline struct {
    ID        string
    Name      string
    Status    PipelineStatus
    CreatedAt time.Time
    UpdatedAt time.Time
}

type Step struct {
    ID           string
    PipelineID   string
    Name         string
    StepOrder    int
    Status       StepStatus
    DependsOn    []string
    Payload      string
    Result       string
    ErrorMessage string
    CreatedAt    time.Time
    UpdatedAt    time.Time
}

---

# Step 11. SQL Migrations

### Create Files
touch db/migrations/001_create_pipelines.up.sql
touch db/migrations/001_create_pipelines.down.sql

---

# Up Migration

Purpose:
* creates schema

### Tables
* pipelines
* steps

### Features
* UUID primary keys
* timestamps
* indexes
* foreign key relations

---

# Down Migration

Purpose:
* rollback schema
DROP TABLE IF EXISTS steps;
DROP TABLE IF EXISTS pipelines;
DROP EXTENSION IF EXISTS "uuid-ossp";

---

# End of Day 1

Completed:

* macOS setup
* Homebrew
* Go
* Docker
* GitHub repo
* Go module
* Project structure
* Dependencies
* PostgreSQL container
* Redis container
* Data models
* SQL migrations

---

# Important Commands

| Command                | Purpose                   |
| ---------------------- | ------------------------- |
| go mod init            | Initialize Go module      |
| go get                 | Install packages          |
| docker compose up -d   | Start containers          |
| touch file             | Create empty file         |
| find . -name "x"       | Search file               |
| mv src dest            | Move/rename file          |
| rm -rf folder          | Delete folder recursively |
