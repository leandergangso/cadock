-- +goose up
create table if not exists workspaces (
    id text primary key,
    name text not null,
    created_at timestamptz not null
);

-- +goose down
drop table if exists workspaces;
