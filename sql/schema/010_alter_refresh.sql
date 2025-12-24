-- +goose Up
ALTER TABLE tokens ALTER COLUMN token TYPE TEXT;

-- +goose Down
ALTER TABLE tokens ALTER COLUMN token TYPE VARCHAR(255);