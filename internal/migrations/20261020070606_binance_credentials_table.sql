-- +goose Up
SELECT 'up SQL query';
create table if not exists binance_credentials (
    user_id uuid primary key references users(id),
    api_key_encrypted bytea not null,
    secret_encrypted bytea not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz
);

-- +goose Down
SELECT 'down SQL query';
drop table if exists binance_credentials;
