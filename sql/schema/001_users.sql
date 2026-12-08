-- +goose Up
CREATE TABLE USERS (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    username text NOT NULL unique CHECK (char_length(username) >= 3),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE USERS;