-- +goose up
create table if not exists members (
    workspace_id text not null,
    user_id text not null,
    role text not null,
    updated_at timestamptz not null,
    created_at timestamptz not null,
    constraint pk_member primary key (workspace_id, user_id),
    constraint fk_member_workspace_id foreign key (workspace_id) references workspaces(id) on delete cascade,
    constraint fk_member_user_id foreign key (user_id) references users(id) on delete cascade
);

-- +goose down
drop table if exists members;
