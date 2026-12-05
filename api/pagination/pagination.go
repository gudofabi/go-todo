package pagination

type Pagination struct {
	Page    int `json:"current_page"`
	PerPage int `json:"per_page"`
}

func New(page, perPage int) Pagination {
	if page < 1 {
		page = 1
	}

	if perPage < 1 {
		perPage = 10
	}

	if perPage > 100 {
		perPage = 100
	}

	return Pagination{
		Page:    page,
		PerPage: perPage,
	}
}

func (p Pagination) Offset() int {
	return (p.Page - 1) * p.PerPage
}

type PaginatedResponse[T any] struct {
	Data        []T   `json:"data"`
	CurrentPage int   `json:"current_page"`
	PerPage     int   `json:"per_page"`
	Total       int64 `json:"total"`
	LastPage    int64 `json:"last_page"`
}

func NewResponse[T any](
	data []T,
	p Pagination,
	total int64,
) PaginatedResponse[T] {
	lastPage := total / int64(p.PerPage)

	if total%int64(p.PerPage) != 0 {
		lastPage++
	}

	if lastPage < 1 {
		lastPage = 1
	}

	return PaginatedResponse[T]{
		Data:        data,
		CurrentPage: p.Page,
		PerPage:     p.PerPage,
		Total:       total,
		LastPage:    lastPage,
	}
}
