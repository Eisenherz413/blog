-- +goose Up
ALTER TABLE
posts
ADD constraint fk_user foreign key (user_id) references users(id);

-- +goose Down
alter table
posts drop constraint fk_user;
