package models

type ItemResponse struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Price    int    `json:"price"`
	SellerID int    `json:"sellerId"`
}

type ItemsListResponse struct {
	Items []ItemResponse `json:"items"`
}

// StatisticResponse содержит все поля статистики, возвращаемые API:
// views, contacts и likes.
type StatisticResponse struct {
	Views    int `json:"views"`
	Contacts int `json:"contacts"`
	Likes    int `json:"likes"`
}

type ErrorResponse struct {
	Result struct {
		Message  string                 `json:"message"`
		Messages map[string]interface{} `json:"messages"`
	} `json:"result"`
	Status string `json:"status"`
}

// DeleteResponse используется для ответа на DELETE запросы
type DeleteResponse struct {
	Result struct {
		Message string `json:"message"`
	} `json:"result"`
	Status string `json:"status"`
}
