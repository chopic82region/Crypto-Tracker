package provider

import "github.com/chopic82region/crypto-tracker/internal/models"

type PriceProvider interface {
	GetLatestPrice(symbol string) (models.Rates, error)
}
