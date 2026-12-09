package helper

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"cleannest/app/model"
)

const defaultRequestTimeout = 10 * time.Second

// RequestContext menyiapkan context dengan timeout standar untuk operasi database.
func RequestContext(c *fiber.Ctx) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.UserContext(), defaultRequestTimeout)
}

// ParamID membaca parameter :id dari URL path dan memastikan bilangan bulat positif.
func ParamID(c *fiber.Ctx) (int64, bool) {
	return ParamNamedID(c, "id")
}

// ParamNamedID membaca parameter bernama dari URL path dan memastikan bilangan bulat positif.
func ParamNamedID(c *fiber.Ctx, name string) (int64, bool) {
	id, err := strconv.ParseInt(c.Params(name), 10, 64)
	if err != nil || id < 1 {
		return 0, false
	}
	return id, true
}

// ParseListQuery membaca query string pagination dengan nilai default aman.
func ParseListQuery(c *fiber.Ctx) model.ListQuery {
	q := model.ListQuery{
		Page:   c.QueryInt("page", 1),
		Limit:  c.QueryInt("limit", 10),
		Search: strings.TrimSpace(c.Query("search")),
		Sort:   c.Query("sort", "id"),
		Order:  strings.ToLower(c.Query("order", "desc")),
	}

	if q.Page < 1 {
		q.Page = 1
	}
	if q.Limit < 1 {
		q.Limit = 10
	}
	if q.Limit > 100 {
		q.Limit = 100
	}
	if q.Order != "asc" && q.Order != "desc" {
		q.Order = "desc"
	}

	return q
}
