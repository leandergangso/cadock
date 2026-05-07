-- name: AddToken :exec
insert into tokens (
    id,
    workspace_id,
    name,
    note,
    scopes,
    expires_at,
    last_used_at,
    created_at
) values ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: FindToken :one
select * from tokens where id = $1;

-- name: ListTokens :many
select * from tokens where workspace_id = $1;

-- name: UpdateTokenLastUsedAt :exec
update tokens set last_used_at = $2 where id = $1;

-- name: DeleteToken :exec
delete from tokens where id = $1;
