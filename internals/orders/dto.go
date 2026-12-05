package orders

import "github.com/jackc/pgx/v5/pgtype"

type OrderResponse struct {
	ID          pgtype.UUID `json:"id"`
	TotalInKobo int64       `json:"total_in_kobo"`
}
