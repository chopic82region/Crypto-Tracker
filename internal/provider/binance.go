package provider

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/chopic82region/crypto-tracker/internal/models"
)

type BinanceProvider struct {
	baseURL string
}

func NewBinanceProvider() *BinanceProvider {
	return &BinanceProvider{
		baseURL: "https://api.binance.com/api/v3/ticker/price",
	}
}

func (b *BinanceProvider) GetLatestPrice(symbol string) (models.Rates, error) {
	url := fmt.Sprintf("%s?symbol=%s", b.baseURL, symbol)

	resp, err := http.Get(url)
	if err != nil {
		return models.Rates{}, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return models.Rates{}, err
	}

	var rate models.Rates

	if err := json.NewDecoder(resp.Body).Decode(&rate); err != nil {
		return models.Rates{}, err
	}

	return rate, nil

}
