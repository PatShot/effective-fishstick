package orders

type createOrderParams struct {
	CustomerId int64 `json:"customerId"`
	Items []orderItem `json:"items"` 
}

type orderItem struct {
	ProductId int64 `json:"productId"`
	Quantity int32 `json:"quantity"`
	PriceInCents int64 `json:"price_in_cents"`
}
