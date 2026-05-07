-- name: AddMagicCode :exec
insert into magic_codes (
    id,
    email,
    code,
    expires_at
) values ($1, $2, $3, $4);

-- name: FindMagicCode :one
select * from magic_codes where id = $1;

-- name: FindMagicCodeByEmail :one
select * from magic_codes where email = $1;

-- name: DeleteMagicCode :exec
delete from magic_codes where id = $1;

-- name: DeleteExpiredMagicCodes :exec
delete from magic_codes where expires_at < now();
