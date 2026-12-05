-- +goose Up
create table if not exists order_items(
    product_id uuid not null references products(id),
    product_variant_id uuid not null references product_variants(id),
    order_id uuid not null references orders(id),
    quantity integer not null default '1'
        check (quantity >= 1),
    created_at timestamptz not null default now()
);

create index if not exists order_items_variant_order_idx on order_items(product_variant_id, order_id);

-- +goose Down
drop table if exists order_items;
