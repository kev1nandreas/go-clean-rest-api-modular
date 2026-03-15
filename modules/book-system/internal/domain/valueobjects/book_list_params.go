package valueobjects

import "fmt"

const (
	defaultBookPage     = 1
	defaultBookPageSize = 10
	maxBookPageSize     = 100
	defaultBookSort     = "created_at"
	defaultBookOrder    = "desc"
)

var allowedBookSorts = map[string]struct{}{
	"id":         {},
	"title":      {},
	"author":     {},
	"created_at": {},
	"updated_at": {},
}

type BookListParams struct {
	Page     int
	PageSize int
	Sort     string
	Order    string
}

func NewBookListParams(page, pageSize int, sort, order string) BookListParams {
	params := BookListParams{
		Page:     page,
		PageSize: pageSize,
		Sort:     sort,
		Order:    order,
	}

	if params.Page < 1 {
		params.Page = defaultBookPage
	}

	if params.PageSize < 1 {
		params.PageSize = defaultBookPageSize
	}

	if params.PageSize > maxBookPageSize {
		params.PageSize = maxBookPageSize
	}

	if _, ok := allowedBookSorts[params.Sort]; !ok {
		params.Sort = defaultBookSort
	}

	if params.Order != "asc" && params.Order != "desc" {
		params.Order = defaultBookOrder
	}

	return params
}

func (p BookListParams) Offset() int {
	return (p.Page - 1) * p.PageSize
}

func (p BookListParams) CacheKey() string {
	return fmt.Sprintf("books:page:%d:size:%d:sort:%s:order:%s", p.Page, p.PageSize, p.Sort, p.Order)
}
