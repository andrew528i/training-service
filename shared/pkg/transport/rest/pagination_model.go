package rest

import "github.com/gofiber/fiber/v3"

const DefaultPageSize = 25

func NewPagination(page int, size int) *Pagination {
	return &Pagination{
		Page: page,
		Size: size,
	}
}

func NewPaginationFromRequest(c fiber.Ctx) *Pagination {
	switch c.Method() {
	case fiber.MethodGet:
		page := fiber.Query[int](c, "page", 1)
		size := fiber.Query[int](c, "size", DefaultPageSize)

		return NewPagination(page, size)

	default:
		return NewPagination(1, DefaultPageSize)
	}
}

// Pagination represents pagination information
// @description Pagination details for paginated responses
type Pagination struct {
	Page int `json:"page" example:"1" description:"Current page number"`
	Size int `json:"size" example:"10" description:"Number of items per page"`
} // @name Pagination

func (p *Pagination) Limit() int {
	if p.Size <= 0 {
		return DefaultPageSize
	}
	return p.Size
}

func (p *Pagination) Offset() int {
	if p.Page <= 1 {
		return 0
	}
	return (p.Page - 1) * p.Limit()
}
