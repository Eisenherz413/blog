-- +goose Up
CREATE TABLE posts (
    id bigserial PRIMARY KEY,
    title text NOT NULL,
    body text NOT NULL,
    user_id bigint NOT NULL,
    created_at timestamp(0) with time zone NOT NULL DEFAULT NOW(),
    updated_at timestamp(0) with time zone NOT NULL DEFAULT NOW()
);
-- +goose Down
DROP TABLE posts;
