package paymentlink

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// CieloClient fala com a API "Link de Pagamento" da Cielo.
// Essa API usa headers MerchantId/MerchantKey em vez de Bearer, então
// não dá para reusar o httpclient.Client (que injeta Authorization).
type CieloClient struct {
	http        *http.Client
	baseURL     string
	merchantID  string
	merchantKey string
}

type CieloConfig struct {
	BaseURL     string
	MerchantID  string
	MerchantKey string
}

func NewCieloClient(cfg CieloConfig) *CieloClient {
	return &CieloClient{
		http:        &http.Client{Timeout: 30 * time.Second},
		baseURL:     strings.TrimRight(cfg.BaseURL, "/"),
		merchantID:  cfg.MerchantID,
		merchantKey: cfg.MerchantKey,
	}
}

func (c *CieloClient) CreateProduct(ctx context.Context, body cieloProductRequest) (*cieloProductResponse, error) {
	if c.merchantID == "" || c.merchantKey == "" {
		return nil, fmt.Errorf("cielo credentials not configured")
	}

	buf, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal cielo payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/public/v1/products", bytes.NewReader(buf))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("MerchantId", c.merchantID)
	req.Header.Set("MerchantKey", c.merchantKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cielo request: %w", err)
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("cielo HTTP %d: %s", resp.StatusCode, string(data))
	}

	var out cieloProductResponse
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("decode cielo response: %w", err)
	}
	// Alguns ambientes devolvem ShortUrl, outros usam Url / Links[rel=self].
	if out.ShortURL == "" {
		switch {
		case out.URL != "":
			out.ShortURL = out.URL
		case len(out.Links) > 0:
			out.ShortURL = out.Links[0].Href
		}
	}
	if out.ShortURL == "" {
		return nil, fmt.Errorf("cielo response without link: %s", string(data))
	}
	return &out, nil
}
