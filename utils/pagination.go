package utils

import "net/http"

type Pagination struct {
	Page       int64 `json:"page"`
	Limit      int64 `json:"limit"`
	TotalItems int64 `json:"total_items"`
	TotalPages int64 `json:"total_pages"`
}

type PaginatedData struct {
	Data       any        `json:"data"`
	Pagination Pagination `json:"pagination"`
}

func SendWithPagination(w http.ResponseWriter, data any, page, limit, count int64) {
	totalPages := count / limit
	if count%limit != 0 {
		totalPages++
	}
	SendData(w, http.StatusOK, PaginatedData{
		Data: data,
		Pagination: Pagination{
			Page:       page,
			Limit:      limit,
			TotalItems: count,
			TotalPages: totalPages,
		},
	})
}
