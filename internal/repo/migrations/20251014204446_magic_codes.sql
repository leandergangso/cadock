-- +goose up
create table if not exists magic_codes (
    id text primary key,
    email text not null,
    code text not null,
    expires_at timestamptz not null,
    constraint uq_magic_email_code unique (email, code)
);

-- +goose down
drop table if exists magic_codes;
