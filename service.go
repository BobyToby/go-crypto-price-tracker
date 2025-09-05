package main

import (
	"encoding/json"
	"net/http"
)

type PriceFetcher interface {
	FetchBTC(*Context) (float64, error)
}

type priceFetcher struct{}

func (f *priceFetcher) FetchBTC(c *Context) (float64, error) {
	return getPrice(c)
}

func getPrice(c *Context) (float64, error) {
	resp, err := http.Get("https://api.coingecko.com/api/v3/simple/price?ids=bitcoin&vs_currencies=usd")
	if err != nil {
		return 0.0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0.0, err
	}

	type GeckoResponce struct {
		BTC map[string]float64 `json:"bitcoin"`
	}

	var data GeckoResponce
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return 0.0, err
	}

	price, ok := data.BTC["usd"]
	if !ok {
		return 0.0, err
	}

	return price, nil
}
