package paymentlink

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/bracomil/bracomil-internal-api-back/cmd/httpclient"
	"github.com/bracomil/bracomil-internal-api-back/cmd/pkg/logger"
)

// Service concentra as duas operações expostas pelo handler:
//   - Lookup: traduz um número de pedido do Bling em (cliente, valor)
//   - CreateLink: monta o payload da Cielo e devolve a URL curta.
type Service struct {
	log   *logger.Logger
	bling *httpclient.Client
	cielo *CieloClient
}

func NewService(log *logger.Logger, bling *httpclient.Client, cielo *CieloClient) *Service {
	return &Service{log: log, bling: bling, cielo: cielo}
}

// isBlankOrZero devolve true para "", "0", "000" etc — nesse caso o fluxo é manual.
func isBlankOrZero(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return true
	}
	for _, r := range s {
		if r != '0' {
			return false
		}
	}
	return true
}

func (s *Service) LookupOrder(ctx context.Context, orderNumber string) (*LookupOrderResponse, error) {
	if isBlankOrZero(orderNumber) {
		return &LookupOrderResponse{Found: false}, nil
	}

	// 1) Lista pedidos filtrando pelo número exato.
	q := url.Values{}
	q.Set("numero", orderNumber)

	var list blingOrderListResponse
	if err := s.bling.DoJSON(ctx, http.MethodGet, "/pedidos/vendas", q, nil, nil, &list); err != nil {
		return nil, fmt.Errorf("list bling orders: %w", err)
	}
	if len(list.Data) == 0 {
		return &LookupOrderResponse{Found: false, OrderNumber: orderNumber}, nil
	}

	// Se vier mais de um com o mesmo número, assume o primeiro — o número é
	// visível pro usuário na tela, então ele viu o pedido que quer.
	head := list.Data[0]

	// 2) Detalhe para pegar nome/fantasia/telefone — o listing não traz contato completo.
	var detail blingOrderDetailResponse
	if err := s.bling.DoJSON(ctx, http.MethodGet, fmt.Sprintf("/pedidos/vendas/%d", head.ID), nil, nil, nil, &detail); err != nil {
		return nil, fmt.Errorf("get bling order detail: %w", err)
	}

	customerName := strings.TrimSpace(detail.Data.Contact.Fantasia)
	phone := firstNonEmpty(detail.Data.Contact.Cell, detail.Data.Contact.Phone)

	// O endpoint de pedidos não sempre traz fantasia/telefone — nesse caso
	// consulta o contato por id para completar.
	if (customerName == "" || phone == "") && detail.Data.Contact.ID != 0 {
		var contact blingContactResponse
		if err := s.bling.DoJSON(ctx, http.MethodGet, fmt.Sprintf("/contatos/%d", detail.Data.Contact.ID), nil, nil, nil, &contact); err == nil {
			if customerName == "" {
				customerName = strings.TrimSpace(contact.Data.Fantasia)
			}
			if customerName == "" {
				customerName = strings.TrimSpace(contact.Data.Name)
			}
			if phone == "" {
				phone = firstNonEmpty(contact.Data.Cell, contact.Data.Phone)
			}
		} else {
			s.log.Error("lookup contact failed", "err", err, "contactId", detail.Data.Contact.ID)
		}
	}

	if customerName == "" {
		customerName = strings.TrimSpace(detail.Data.Contact.Name)
	}

	amount := detail.Data.Total
	if amount == 0 {
		amount = head.Total
	}

	return &LookupOrderResponse{
		Found:         true,
		OrderNumber:   orderNumber,
		CustomerName:  customerName,
		CustomerPhone: sanitizePhone(phone),
		Amount:        amount,
	}, nil
}

func (s *Service) CreateLink(ctx context.Context, req CreateLinkRequest) (*CreateLinkResponse, error) {
	// A Cielo recusa um nome vazio ou com mais de 128 caracteres.
	name := strings.TrimSpace(req.ProductName)
	if name == "" {
		return nil, fmt.Errorf("productName is required")
	}
	if len(name) > 128 {
		name = name[:128]
	}

	soft := ""
	if !isBlankOrZero(req.OrderNumber) {
		// A Cielo limita o SoftDescriptor a 13 caracteres alfanuméricos.
		raw := "PED" + strings.TrimSpace(req.OrderNumber)
		soft = truncate(sanitizeDescriptor(raw), 13)
	}

	payload := cieloProductRequest{
		Type:           "Asset",
		Name:           name,
		Price:          req.AmountCents,
		Weight:         0,
		Expiration:     3,
		SoftDescriptor: soft,
		Shipping:       cieloShipping{Type: "WithoutShipping"},
		Sale: cieloSaleOptions{
			MaxNumberOfInstallments: req.Installments,
		},
	}

	resp, err := s.cielo.CreateProduct(ctx, payload)
	if err != nil {
		return nil, err
	}
	return &CreateLinkResponse{ID: resp.ProductID, ShortURL: resp.ShortURL}, nil
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func sanitizeDescriptor(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= '0' && r <= '9') || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// sanitizePhone mantém apenas dígitos — necessário para montar wa.me/<numero>.
func sanitizePhone(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
