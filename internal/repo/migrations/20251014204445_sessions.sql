-- +goose up
create table if not exists sessions (
    id text primary key,
    user_id text not null,
    country_code char(2) not null,
    ip_address inet not null,
    user_agent text not null,
    last_used_at timestamptz not null,
    expires_at timestamptz not null,
    created_at timestamptz not null,
    constraint fk_session_user_id foreign key (user_id) references users(id) on delete cascade
);
create index if not exists idx_session_user_id on sessions(user_id);

-- +goose down
drop table if exists sessions;
drop index if exists idx_session_user_id;
