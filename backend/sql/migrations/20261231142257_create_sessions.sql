-- +goose Up
CREATE TABLE sessions (
    token TEXT PRIMARY KEY,
    data BYTEA NOT NULL,
    expiry TIMESTAMPTZ NOT NULL
);

CREATE INDEX sessions_expiry_idx ON sessions (expiry);

GRANT SELECT, INSERT, UPDATE, DELETE ON sessions TO attendance;

-- +goose Down
DROP TABLE sessions;
