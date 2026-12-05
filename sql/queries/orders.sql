-- name: CreateOrder :one
insert into orders (user_id, status, amount, currency) values ($1 , $2, $3, $4) returning id;

-- name: CreateOrderItems :exec
insert into order_items (product_id, product_variant_id, order_id, quantity) values ($1, $2, $3, $4);

-- name: GetOrderById :one
select * from orders where id = $1 and user_id = $2 and status = 'pending';

-- name: GetOrderForUser :one
select * from orders where id = $1 and user_id = $2;

-- name: GetOrdersByUser :many
select id, user_id, status, amount, currency, created_at, updated_at
from orders
where user_id = $1
order by created_at desc
limit $2 offset $3;

-- name: GetOrderItems :many
select oi.product_id, oi.product_variant_id, oi.quantity,
    p.name as product_name, pv.size, pv.color, pv.price_in_kobo
from order_items oi
join products p on p.id = oi.product_id
join product_variants pv on pv.id = oi.product_variant_id
where oi.order_id = $1
order by p.name;