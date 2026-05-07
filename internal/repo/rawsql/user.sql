-- name: AddUser :exec
insert into users (
    id,
    email,
    created_at 
) values ($1, $2, $3);

-- name: FindUser :one
select * from users where id = $1;

-- name: FindUserByEmail :one
select * from users where email = $1;

-- name: UpdateUserEmail :exec
update users set email = $2 where id = $1;

-- name: DeleteUser :exec
delete from users where id = $1;
