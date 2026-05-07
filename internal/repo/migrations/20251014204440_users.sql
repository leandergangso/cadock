-- +goose up
create table if not exists users (
    id text primary key,
    email text not null,
    created_at timestamptz not null
);
create unique index if not exists uidx_user_email on users(email);

-- +goose down
drop table if exists users;
drop index if exists uidx_user_email;
