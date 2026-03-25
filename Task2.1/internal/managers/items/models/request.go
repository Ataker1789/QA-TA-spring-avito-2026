package models

type CreateItemRequest struct {
	Name     string `json:"name"`
	Price    int    `json:"price"`
	SellerID int    `json:"sellerId"`
}

// CreateItemRequestWithoutPrice используется для теста отсутствия поля price
type CreateItemRequestWithoutPrice struct {
	Name     string `json:"name"`
	SellerID int    `json:"sellerId"`
}
