package filters

import "go-todo/pagination"

type TodoFilter struct {
	Search    string
	Completed *bool
	SortBy    string
	SortOrder string

	pagination.Pagination
}
