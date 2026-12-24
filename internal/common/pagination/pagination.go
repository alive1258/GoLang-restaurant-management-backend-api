package pagination

import (
	"strconv"
	"github.com/labstack/echo/v4"
)

type Params struct {
	Page, Limit int
	Sort, Order string
}

type Meta struct {
	Page, Limit, TotalPages int
	Total                   int64
}

func Parse(c echo.Context) Params {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 { page = 1 }
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit < 1 || limit > 100 { limit = 20 }
	order := c.QueryParam("order")
	if order != "asc" && order != "desc" { order = "desc" }
	return Params{Page: page, Limit: limit, Sort: c.QueryParam("sort"), Order: order}
}

func BuildMeta(p Params, total int64) Meta {
	tp := int((total + int64(p.Limit) - 1) / int64(p.Limit))
	return Meta{Page: p.Page, Limit: p.Limit, Total: total, TotalPages: tp}
}
