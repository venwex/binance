-- +goose Up
create table if not exists users (
    id uuid primary key,
    telegram_id bigint unique not null,
    username varchar(255),
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz
);

-- +goose Down
drop table if exists users;