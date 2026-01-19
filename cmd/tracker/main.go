package main

import (
	"fmt"
	"log"

	"github.com/chopic82region/crypto-tracker/internal/provider"
)

func main() {

	p := provider.NewBinanceProvider()

	symbol := "BTCUSDT"
	rate, err := p.GetLatestPrice(symbol)
	if err != nil {
		log.Fatalf("Ошибка при получении данных: %v", err)
	}

	price, err := rate.GetPrice()
	if err != nil {
		log.Fatalf("Ошибка преобразования цены: %v", err)
	}

	fmt.Printf("Текущий курс %s: %.2f\n", rate.Symbol, price)
}
