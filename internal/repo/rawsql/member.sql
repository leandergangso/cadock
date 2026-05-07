-- name: AddMember :exec
insert into members (
    workspace_id,
    user_id,
    role,
    updated_at,
    created_at
) values ($1, $2, $3, $4, $5);

-- name: FindMember :one
select u.*, m.role from users u join members m on m.user_id = u.id where m.workspace_id = $1 and m.user_id = $2;

-- name: FindMemberByEmail :one
select u.*, m.role from users u join members m on m.user_id = u.id where m.workspace_id = $1 and u.email = $2;

-- name: FindMemberRole :one
select role from members where workspace_id = $1 and user_id = $2;

-- name: FindMembers :many
select * from members where user_id = $1;

-- name: ListMembers :many
select u.*, m.role from users u join members m on m.user_id = u.id where m.workspace_id = $1;

-- name: UpdateMemberRole :exec
update members set role = $3 where workspace_id = $1 and user_id = $2;

-- name: DeleteMember :exec
delete from members where workspace_id = $1 and user_id = $2;
