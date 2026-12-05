package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"go-todo/filters"
	"go-todo/pagination"
	"go-todo/response"
	"go-todo/services"
)

type TodoHandler struct {
	service services.TodoService
}

type TodoRequest struct {
	Title       string  `json:"title"`
	Description *string `json:"description"`
	Completed   bool    `json:"completed"`
}

// GET /api/todos
func (h *TodoHandler) Index(
	w http.ResponseWriter,
	r *http.Request,
) {
	// Retrieve URL query parameters.
	query := r.URL.Query()

	// Convert pagination parameters from string to int.
	page, _ := strconv.Atoi(query.Get("page"))
	perPage, _ := strconv.Atoi(query.Get("per_page"))

	// Construct the filter parameters.
	filter := filters.TodoFilter{
		Search:    query.Get("search"),
		SortBy:    query.Get("sort_by"),
		SortOrder: query.Get("sort_order"),

		Pagination: pagination.New(page, perPage),
	}

	// Apply completed status filter if provided.
	if query.Has("completed") {
		completed, err := strconv.ParseBool(
			query.Get("completed"),
		)

		if err != nil {
			response.Error(w, 400, "Invalid completed filter")
			return
		}

		filter.Completed = &completed
	}

	// Pass the filter to the service.
	todos, err := h.service.FindAll(filter)

	if err != nil {
		response.Error(w, 500, "Failed to retrieve todos")
		return
	}

	// Return paginated results as JSON.
	response.JSON(w, 200, todos)
}

// GET /api/todos/{id}
func (h *TodoHandler) Show(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)

	if err != nil || id == 0 {
		response.Error(w, 400, "Invalid todo ID")
		return
	}

	todo, err := h.service.FindByID(id)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.Error(w, 404, "Todo not found")
			return
		}

		response.Error(w, 500, "Failed to retrieve todo")
		return
	}

	response.JSON(w, 200, todo)
}

// POST /api/todos
func (h *TodoHandler) Store(w http.ResponseWriter, r *http.Request) {
	var request TodoRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		response.Error(w, 400, "Invalid request body")
		return
	}

	if !validTitle(request.Title) {
		response.Error(w, 422, "Title must contain 1 to 255 characters")
		return
	}

	todo, err := h.service.Create(
		request.Title,
		request.Description,
	)

	if err != nil {
		response.Error(w, 500, "Failed to create todo")
		return
	}

	response.JSON(w, 201, todo)
}

// PUT /api/todos/{id}
func (h *TodoHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)

	if err != nil || id == 0 {
		response.Error(w, 400, "Invalid todo ID")
		return
	}

	var request TodoRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		response.Error(w, 400, "Invalid request body")
		return
	}

	if !validTitle(request.Title) {
		response.Error(w, 422, "Title must contain 1 to 255 characters")
		return
	}

	todo, err := h.service.Update(
		id,
		request.Title,
		request.Description,
		request.Completed,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.Error(w, 404, "Todo not found")
			return
		}

		response.Error(w, 500, "Failed to update todo")
		return
	}

	response.JSON(w, 200, todo)
}

// PATCH /api/todos/{id}/complete
func (h *TodoHandler) Complete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)

	if err != nil || id == 0 {
		response.Error(w, 400, "Invalid todo ID")
		return
	}

	err = h.service.Complete(id)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.Error(w, 404, "Todo not found")
			return
		}

		response.Error(w, 500, "Failed to complete todo")
		return
	}

	response.JSON(w, 200, map[string]string{
		"message": "Todo completed successfully",
	})
}

// DELETE /api/todos/{id}
func (h *TodoHandler) Destroy(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)

	if err != nil || id == 0 {
		response.Error(w, 400, "Invalid todo ID")
		return
	}

	err = h.service.Delete(id)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.Error(w, 404, "Todo not found")
			return
		}

		response.Error(w, 500, "Failed to delete todo")
		return
	}

	response.JSON(w, 200, map[string]string{
		"message": "Todo deleted successfully",
	})
}

func validTitle(title string) bool {
	length := utf8.RuneCountInString(strings.TrimSpace(title))

	return length > 0 && length <= 255
}
