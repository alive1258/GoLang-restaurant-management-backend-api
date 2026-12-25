package pagination

import (
	"strconv"

	"github.com/labstack/echo/v4"
)

type Params struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Sort  string `json:"sort"`
	Order string `json:"order"`
}

type Meta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int `json:"total_pages"`
}

func Parse(c echo.Context) Params {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit < 1 || limit > 100 {
		limit = 20
	}
	sort := c.QueryParam("sort")
	order := c.QueryParam("order")
	if order != "asc" && order != "desc" {
		order = "desc"
	}
	return Params{Page: page, Limit: limit, Sort: sort, Order: order}
}

func BuildMeta(p Params, total int64) Meta {
	totalPages := int((total + int64(p.Limit) - 1) / int64(p.Limit))
	return Meta{Page: p.Page, Limit: p.Limit, Total: total, TotalPages: totalPages}
}