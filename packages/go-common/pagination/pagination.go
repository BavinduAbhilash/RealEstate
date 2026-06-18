package pagination

import (
	"net/http"
	"strconv"
)

type Page struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int `json:"total"`
}

func FromRequest(r *http.Request, defaultSize int, maxSize int) Page {
	page := parsePositive(r.URL.Query().Get("page"), 1)
	size := parsePositive(r.URL.Query().Get("page_size"), defaultSize)
	if maxSize > 0 && size > maxSize {
		size = maxSize
	}
	return Page{Page: page, PageSize: size}
}

func (p Page) Offset() int {
	return (p.Page - 1) * p.PageSize
}

func parsePositive(raw string, fallback int) int {
	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed < 1 {
		return fallback
	}
	return parsed
}
