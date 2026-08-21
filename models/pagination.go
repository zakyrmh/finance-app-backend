package models

import "strconv"

// Pagination merepresentasikan parameter pagination untuk query
type Pagination struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
}

// Offset menghitung offset query SQL
func (p Pagination) Offset() int {
	if p.Page <= 0 {
		return 0
	}
	return (p.Page - 1) * p.Limit
}

// ParsePagination mengekstrak page & limit dari string query parameter dengan nilai default
func ParsePagination(pageStr, limitStr string) Pagination {
	page := 1
	limit := 20

	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
		if l > 100 {
			limit = 100 // Batasi maksimum limit per halaman demi efisiensi resource
		} else {
			limit = l
		}
	}

	return Pagination{
		Page:  page,
		Limit: limit,
	}
}

// PaginatedResponse membungkus data list dengan metadata pagination
type PaginatedResponse struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Data  any `json:"data"`
}
