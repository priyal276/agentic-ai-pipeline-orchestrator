CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE pipelines (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name       VARCHAR(255) NOT NULL,
    status     VARCHAR(50)  NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP    NOT NULL DEFAULT NOW()
);

CREATE TABLE steps (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    pipeline_id   UUID         NOT NULL REFERENCES pipelines(id) ON DELETE CASCADE,
    name          VARCHAR(255) NOT NULL,
    step_order    INT          NOT NULL,
    status        VARCHAR(50)  NOT NULL DEFAULT 'pending',
    depends_on    TEXT[]       NOT NULL DEFAULT '{}',
    payload       TEXT         NOT NULL DEFAULT '',
    result        TEXT         NOT NULL DEFAULT '',
    error_message TEXT         NOT NULL DEFAULT '',
    created_at    TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMP    NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_steps_pipeline_id ON steps(pipeline_id);
CREATE INDEX idx_steps_status ON steps(status);