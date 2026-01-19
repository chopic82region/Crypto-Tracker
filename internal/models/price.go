package models

import (
	"strconv"
)

type Rates struct {
	Symbol   string `json:"symbol"`
	PriceStr string `json:"price"`
}

// GetPrice возвращает цену как float64
func (r *Rates) GetPrice() (float64, error) {
	return strconv.ParseFloat(r.PriceStr, 64)
}
