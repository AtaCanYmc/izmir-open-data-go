package endpoints

import (
	"context"

	"github.com/AtaCanYmc/izmir-open-data-go/client"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// AskidaIzmirimKartIstatistik represents the statistics for suspended IzmirimKart.
type AskidaIzmirimKartIstatistik struct {
	AskidaBekleyenKart int     `json:"AskidaBekleyenKart"`
	AskidanAlinanKart  int     `json:"AskidanAlinanKart"`
	ToplamOdenenTutar  float64 `json:"ToplamOdenenTutar"`
}

// IztekEndpoint contains IZTEK related API methods.
type IztekEndpoint struct {
	Client *client.Client
}

// NewIztekEndpoint creates a new IztekEndpoint.
func NewIztekEndpoint(client *client.Client) *IztekEndpoint {
	return &IztekEndpoint{Client: client}
}

// GetAskidaIzmirimKartIstatistik fetches statistics for suspended IzmirimKarts.
func (e *IztekEndpoint) GetAskidaIzmirimKartIstatistik(ctx context.Context) (*AskidaIzmirimKartIstatistik, error) {
	return client.Get[*AskidaIzmirimKartIstatistik](ctx, e.Client, "iztek/askidaizmirimkart")
}
