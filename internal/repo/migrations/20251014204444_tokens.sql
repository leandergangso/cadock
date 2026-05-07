-- +goose up
create table if not exists tokens (
    id text primary key,
    workspace_id text not null,
    name text not null,
    note text not null,
    scopes text[] not null,
    expires_at timestamptz,
    last_used_at timestamptz,
    created_by text,
    created_at timestamptz not null,
    constraint fk_token_workspace_id foreign key (workspace_id) references workspaces(id) on delete set null,
    constraint uq_token_name unique (workspace_id, name)
);
create index if not exists idx_token_workspace_id on tokens(workspace_id);

-- +goose down
drop table if exists tokens;
drop index if exists idx_token_workspace_id;
