-- name: AddInvite :exec
insert into invites (
    id,
    workspace_id,
    email,
    role,
    expires_at,
    created_at
) values ($1, $2, $3, $4, $5, $6);

-- name: FindInvite :one
select * from invites where id = $1;

-- name: FindInviteByEmail :one
select * from invites where workspace_id = $1 and email = $2;

-- name: ListInvites :many
select * from invites where workspace_id = $1;

-- name: DeleteInvite :exec
delete from invites where id = $1;
