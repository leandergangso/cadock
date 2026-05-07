-- name: AddWorkspace :exec
insert into workspaces (
    id,
    name,
    created_at 
) values ($1, $2, $3);

-- name: FindWorkspace :one
select w.*, wm.role from workspaces w join members wm on wm.workspace_id = w.id where w.id = $1;

-- name: ListWorkspaces :many
select w.*, wm.role from workspaces w join members wm on wm.workspace_id = w.id where wm.user_id = $1;

-- name: UpdateWorkspaceName :exec
update workspaces set name = $2 where id = $1;

-- name: DeleteWorkspace :exec
delete from workspaces where id = $1;
