package orders

import "github.com/jackc/pgx/v5/pgtype"

type OrderResponse struct {
	ID          pgtype.UUID `json:"id"`
	TotalInKobo int64       `json:"total_in_kobo"`
}

type OrderSummary struct {
	ID           pgtype.UUID        `json:"id"`
	Status       string             `json:"status"`
	AmountInKobo int64              `json:"amount_in_kobo"`
	Currency     string             `json:"currency"`
	CreatedAt    pgtype.Timestamptz `json:"created_at"`
}

type OrderItem struct {
	ProductID        pgtype.UUID `json:"product_id"`
	ProductVariantID pgtype.UUID `json:"product_variant_id"`
	ProductName      string      `json:"product_name"`
	Size             pgtype.Text `json:"size"`
	Color            pgtype.Text `json:"color"`
	PriceInKobo      int32       `json:"price_in_kobo"`
	Quantity         int32       `json:"quantity"`
}

type OrderDetail struct {
	OrderSummary
	Items []OrderItem `json:"items"`
}
