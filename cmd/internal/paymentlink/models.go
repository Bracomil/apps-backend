package paymentlink

// LookupOrderResponse é o retorno de GET /payment-link/orders/:number.
// Quando o número não existe no Bling, Found é false e os demais campos
// vêm zerados — o front então libera a digitação manual do valor.
type LookupOrderResponse struct {
	Found         bool    `json:"found"`
	OrderNumber   string  `json:"orderNumber"`
	CustomerName  string  `json:"customerName"`
	CustomerPhone string  `json:"customerPhone,omitempty"`
	Amount        float64 `json:"amount"`
}

// CreateLinkRequest é o payload de POST /payment-link.
// Amount em centavos para evitar arredondamento ao serializar JSON.
type CreateLinkRequest struct {
	OrderNumber  string `json:"orderNumber"`
	ProductName  string `json:"productName" validate:"required"`
	AmountCents  int64  `json:"amountCents"  validate:"required,gt=0"`
	Installments int    `json:"installments" validate:"required,gte=1,lte=24"`
}

// CreateLinkResponse — URL curta é o que vai para o WhatsApp.
type CreateLinkResponse struct {
	ID       string `json:"id,omitempty"`
	ShortURL string `json:"shortUrl"`
}

// Payload enviado à API Cielo "Link de Pagamento".
// Price em centavos, Expiration em dias.
type cieloProductRequest struct {
	Type           string              `json:"Type"`
	Name           string              `json:"Name"`
	Price          int64               `json:"Price"`
	Weight         int                 `json:"Weight"`
	Expiration     int                 `json:"Expiration"`
	SoftDescriptor string              `json:"SoftDescriptor,omitempty"`
	Shipping       cieloShipping       `json:"Shipping"`
	Sale           cieloSaleOptions    `json:"Sale,omitempty"`
}

type cieloShipping struct {
	Type string `json:"Type"`
}

type cieloSaleOptions struct {
	// Máximo de parcelas aceitas pelo link de pagamento.
	MaxNumberOfInstallments int `json:"MaxNumberOfInstallments,omitempty"`
}

type cieloProductResponse struct {
	ProductID string `json:"Id,omitempty"`
	ShortURL  string `json:"ShortUrl,omitempty"`
	// Alguns ambientes devolvem o link no campo URL / Links.
	URL   string      `json:"Url,omitempty"`
	Links []cieloLink `json:"Links,omitempty"`
}

type cieloLink struct {
	Href string `json:"Href"`
	Rel  string `json:"Rel"`
}

// blingOrderListResponse e blingOrderDetailResponse descrevem só os campos
// que esta feature consome — outros campos do Bling são ignorados pelo decoder.
type blingOrderListItem struct {
	ID      int64   `json:"id"`
	Numero  string  `json:"numero"`
	Total   float64 `json:"total"`
	Contact struct {
		ID int64 `json:"id"`
	} `json:"contato"`
}

type blingOrderListResponse struct {
	Data []blingOrderListItem `json:"data"`
}

type blingOrderDetail struct {
	ID      int64   `json:"id"`
	Numero  string  `json:"numero"`
	Total   float64 `json:"total"`
	Contact struct {
		ID       int64  `json:"id"`
		Name     string `json:"nome"`
		Fantasia string `json:"fantasia"`
		Phone    string `json:"telefone"`
		Cell     string `json:"celular"`
	} `json:"contato"`
}

type blingOrderDetailResponse struct {
	Data blingOrderDetail `json:"data"`
}

type blingContactResponse struct {
	Data struct {
		ID       int64  `json:"id"`
		Name     string `json:"nome"`
		Fantasia string `json:"fantasia"`
		Phone    string `json:"telefone"`
		Cell     string `json:"celular"`
	} `json:"data"`
}
