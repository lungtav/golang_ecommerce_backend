-- name: CreateCategory :exec
insert into categories (name) values ($1);

-- name: GetCategoryById :one
select id, name from categories where id = $1;

-- name: ListCategories :many
select id, name, created_at from categories order by name;