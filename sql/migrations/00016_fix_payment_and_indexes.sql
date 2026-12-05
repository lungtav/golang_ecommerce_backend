-- +goose Up
-- A payment is only paid once the provider confirms it. The original default
-- marked every pending payment as paid the moment it was created.
alter table payments alter column paid_at drop default;

-- 00013 reused the index name from 00011, so this index was never created.
create index if not exists order_items_variant_order_idx on order_items(product_variant_id, order_id);

-- Support lookups used by the cart and checkout flows.
create index if not exists refresh_tokens_user_id_idx on refresh_tokens(user_id);
create index if not exists verification_tokens_user_id_idx on verification_tokens(user_id);
create index if not exists payments_status_idx on payments(status);

-- +goose Down
drop index if exists payments_status_idx;
drop index if exists verification_tokens_user_id_idx;
drop index if exists refresh_tokens_user_id_idx;
drop index if exists order_items_variant_order_idx;
alter table payments alter column paid_at set default now();
