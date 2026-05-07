-- +goose up
create table if not exists invites (
    id text primary key,
    workspace_id text not null,
    email text not null,
    role text not null,
    expires_at timestamptz not null,
    created_at timestamptz not null,
    constraint fk_invite_workspace_id foreign key (workspace_id) references workspaces(id) on delete cascade,
    constraint uq_invite_workspace_email unique (workspace_id, email)
);

-- +goose down
drop table if exists invites;
