-- name: AddSession :exec
insert into sessions (
    id,
    user_id,
    country_code,
    ip_address,
    user_agent,
    last_used_at,
    expires_at,
    created_at
) values ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: FindSession :one
select * from sessions where id = $1;

-- name: ListSessionsByUserID :many
select * from sessions where user_id = $1;

-- name: SetSessionLastUsedAt :exec
update sessions set last_used_at = $2 where id = $1;

-- name: DeleteSession :exec
delete from sessions where id = $1;
