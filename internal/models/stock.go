package models

import "time"

// StockApiResponse representa la respuesta de la API externa con paginación.
type StockApiResponse struct {
	Items    []StockItem `json:"items"`
	NextPage string      `json:"next_page"`
}

// StockItem mapea la estructura de una calificación recibida de la API externa.
type StockItem struct {
	Ticker     string    `json:"ticker"`
	TargetFrom string    `json:"target_from"`
	TargetTo   string    `json:"target_to"`
	Company    string    `json:"company"`
	Action     string    `json:"action"`
	Brokerage  string    `json:"brokerage"`
	RatingFrom string    `json:"rating_from"`
	RatingTo   string    `json:"rating_to"`
	Time       time.Time `json:"time"`
}

// StockRating representa la calificación de una acción con tipos de datos para cálculos.
type StockRating struct {
	Ticker     string    `json:"ticker"`
	Company    string    `json:"company"`
	Brokerage  string    `json:"brokerage"`
	Action     string    `json:"action"`
	RatingFrom string    `json:"rating_from"`
	RatingTo   string    `json:"rating_to"`
	TargetFrom float64   `json:"target_from"`
	TargetTo   float64   `json:"target_to"`
	CreatedAt  time.Time `json:"created_at"`
}
