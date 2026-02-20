package models

type PaginationOptions struct {
	Limit  int
	Offset int
}

type Pagination struct {
	CurrentPage int `json:"current_page"`
	From        int `json:"from"`
	LastPage    int `json:"last_page"`
	PageSize    int `json:"page_size"`
	To          int `json:"to"`
	Total       int `json:"total"`
}

type Paginated[T any] struct {
	Data       T          `json:"data"`
	Pagination Pagination `json:"pagination"`
}
