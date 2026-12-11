CREATE TABLE users (
    id         BIGSERIAL PRIMARY KEY,
    username   TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE repos (
    id      BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    owner   TEXT NOT NULL,
    name    TEXT NOT NULL,
    UNIQUE (owner, name)
);

CREATE TABLE time_entries (
    id           BIGSERIAL PRIMARY KEY,
    repo_id      BIGINT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
    issue_number INT NOT NULL,
    issue_title  TEXT NOT NULL DEFAULT '',
    started_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    ended_at     TIMESTAMPTZ,
    note         TEXT NOT NULL DEFAULT '',
    CHECK (ended_at IS NULL OR ended_at >= started_at)
);

CREATE INDEX time_entries_repo ON time_entries (repo_id, started_at);
-- At most one running timer (ended_at IS NULL), enforced by the database itself.
CREATE UNIQUE INDEX time_entries_one_running ON time_entries ((true)) WHERE ended_at IS NULL;
