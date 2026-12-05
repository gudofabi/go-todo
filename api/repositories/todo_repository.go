package repositories

import (
	"database/sql"
	"strings"

	"go-todo/config"
	"go-todo/filters"
	"go-todo/models"
)

type TodoRepository struct{}

func (r *TodoRepository) FindAll(
	// Receive search, filter, sorting, and pagination parameters.
	filter filters.TodoFilter,

	// Return three values:
	// 1. A slice of Todo records
	// 2. Total number of matching records
	// 3. An error if something fails
) ([]models.Todo, int64, error) {

	// Initialize a slice of strings to store SQL conditions.
	// "1 = 1" is always true and makes it easier
	// to append additional AND conditions dynamically.
	conditions := []string{"1 = 1"}

	// Initialize an empty slice that accepts any data type.
	// This stores the values for SQL placeholders (?).
	// It can contain strings, integers, booleans, etc.
	args := []any{}

	// ========================================
	// SEARCH
	// ========================================

	// Check whether the user provided a search keyword.
	if filter.Search != "" {

		// Append a search condition to the conditions slice.
		// Search both the title and description columns.
		// The parentheses group the OR conditions together.
		conditions = append(
			conditions,
			"(title LIKE ? OR description LIKE ?)",
		)

		// Add MySQL wildcard characters (%) before and
		// after the keyword to allow partial matching.
		// Example: "Go" becomes "%Go%".
		search := "%" + filter.Search + "%"

		// Add the search keyword twice because the
		// SQL condition contains two placeholders (?).
		// First value: title
		// Second value: description
		args = append(args, search, search)
	}

	// ========================================
	// FILTERING
	// ========================================

	// Completed is a boolean pointer (*bool).
	// nil   = No status filter
	// true  = Completed tasks
	// false = Pending tasks
	if filter.Completed != nil {

		// Add a condition for the completed column.
		conditions = append(
			conditions,
			"completed = ?",
		)

		// Dereference the boolean pointer using *.
		// Retrieve the actual true or false value.
		args = append(args, *filter.Completed)
	}

	// Join all conditions using the AND operator.
	// Example:
	// WHERE 1 = 1
	// AND (title LIKE ? OR description LIKE ?)
	// AND completed = ?
	where := " WHERE " + strings.Join(conditions, " AND ")

	// ========================================
	// COUNT TOTAL RECORDS
	// ========================================

	// Declare a variable to store the total number
	// of records matching the search and filters.
	// The initial value of int64 is 0.
	var total int64

	// Build a separate COUNT query.
	// This counts all matching records without
	// applying pagination (LIMIT and OFFSET).
	countQuery := "SELECT COUNT(*) FROM todos" + where

	// Execute the COUNT query using QueryRow()
	// because COUNT(*) returns a single row.
	//
	// args... expands the slice into individual arguments
	// for the SQL placeholders.
	//
	// Scan(&total) stores the count in the total variable.
	// &total passes the memory address so Scan can modify it.
	err := config.DB.QueryRow(
		countQuery,
		args...,
	).Scan(&total)

	// Check if the count query failed.
	if err != nil {

		// Return no Todo records, zero total, and the error.
		return nil, 0, err
	}

	// ========================================
	// SORTING
	// ========================================

	// Define a map of allowed sorting columns.
	// Key: Value received from the API request.
	// Value: Actual database column name.
	//
	// This prevents users from injecting arbitrary
	// SQL expressions through the sort_by parameter.
	allowedColumns := map[string]string{
		"id":         "id",
		"title":      "title",
		"completed":  "completed",
		"created_at": "created_at",
		"updated_at": "updated_at",
	}

	// Retrieve the column from the map.
	//
	// sortBy contains the database column name.
	// exists is a boolean indicating whether
	// the requested key exists in the map.
	sortBy, exists := allowedColumns[filter.SortBy]

	// If the requested column does not exist
	// in the allowlist, use "id" as the default.
	if !exists {
		sortBy = "id"
	}

	// Set descending order as the default.
	sortOrder := "DESC"

	// EqualFold compares strings without considering
	// uppercase or lowercase differences.
	//
	// "asc", "ASC", and "Asc" are all accepted.
	if strings.EqualFold(filter.SortOrder, "asc") {
		sortOrder = "ASC"
	}

	// ========================================
	// BUILD THE MAIN SQL QUERY
	// ========================================

	// Backticks (`) allow us to write a multiline string.
	// Select the specific columns needed by the Todo model.
	query := `
		SELECT id, title, description, completed,
		       created_at, updated_at
		FROM todos
	` + where +

		// Append the validated sorting column and direction.
		" ORDER BY " + sortBy + " " + sortOrder +

		// Use id DESC as a secondary sorting condition.
		// This provides consistent ordering when multiple
		// records have the same primary sorting value.
		//
		// LIMIT determines how many records to retrieve.
		// OFFSET determines how many records to skip.
		", id DESC LIMIT ? OFFSET ?"

	// ========================================
	// PAGINATION
	// ========================================

	// Append pagination values to the SQL arguments.
	//
	// PerPage is the maximum number of records per page.
	// Offset() calculates how many records to skip.
	//
	// Formula: (Page - 1) * PerPage
	//
	// Example:
	// Page = 3
	// PerPage = 5
	// Offset = 10
	args = append(
		args,
		filter.PerPage,
		filter.Offset(),
	)

	// ========================================
	// EXECUTE THE MAIN QUERY
	// ========================================

	// Execute the SQL query with all parameter values.
	//
	// Query() is used because the SQL statement
	// can return multiple rows.
	//
	// rows contains the database result set.
	// err contains any execution error.
	rows, err := config.DB.Query(query, args...)

	// Check whether the query failed.
	if err != nil {
		return nil, 0, err
	}

	// Schedule the result set to close when
	// the FindAll() method finishes.
	//
	// This releases database resources even when
	// the method returns early because of an error.
	defer rows.Close()

	// ========================================
	// PROCESS THE QUERY RESULTS
	// ========================================

	// Create an empty slice of Todo models.
	//
	// models.Todo = element type
	// 0 = initial slice length
	//
	// An empty slice will serialize to [] instead of null
	// when returned as JSON.
	todos := make([]models.Todo, 0)

	// Move through the database result set one row at a time.
	//
	// rows.Next() returns true when another row is available.
	// It returns false when there are no more rows
	// or an iteration error occurs.
	for rows.Next() {

		// Declare a new Todo struct for the current row.
		// Its fields initially contain their zero values.
		var todo models.Todo

		// Scan copies the database column values into
		// the corresponding Todo struct fields.
		//
		// The order must match the SELECT statement.
		//
		// The & operator passes each field's memory address
		// so Scan() can assign values directly.
		err := rows.Scan(
			&todo.ID,
			&todo.Title,
			&todo.Description,
			&todo.Completed,
			&todo.CreatedAt,
			&todo.UpdatedAt,
		)

		// Check whether mapping the database values
		// to the Todo struct failed.
		if err != nil {
			return nil, 0, err
		}

		// Append the populated Todo struct to the slice.
		// Repeat this process for every database row.
		todos = append(todos, todo)
	}

	// ========================================
	// RETURN THE RESULT
	// ========================================

	// Return the three expected values:
	//
	// todos      = Paginated list of matching records
	// total      = Total matching records before pagination
	// rows.Err() = Any error that occurred during iteration
	//
	// rows.Err() returns nil if iteration was successful.
	return todos, total, rows.Err()
}

func (r *TodoRepository) FindByID(
	id uint64,
) (*models.Todo, error) {
	var todo models.Todo

	query := `
		SELECT id, title, description, completed,
		       created_at, updated_at
		FROM todos
		WHERE id = ?
	`

	err := config.DB.QueryRow(query, id).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Description,
		&todo.Completed,
		&todo.CreatedAt,
		&todo.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &todo, nil
}

func (r *TodoRepository) Create(
	todo *models.Todo,
) error {
	query := `
		INSERT INTO todos (title, description, completed)
		VALUES (?, ?, ?)
	`

	result, err := config.DB.Exec(
		query,
		todo.Title,
		todo.Description,
		todo.Completed,
	)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()

	if err != nil {
		return err
	}

	created, err := r.FindByID(uint64(id))

	if err != nil {
		return err
	}

	*todo = *created

	return nil
}

func (r *TodoRepository) Update(
	todo *models.Todo,
) error {
	query := `
		UPDATE todos
		SET title = ?, description = ?, completed = ?
		WHERE id = ?
	`

	_, err := config.DB.Exec(
		query,
		todo.Title,
		todo.Description,
		todo.Completed,
		todo.ID,
	)

	if err != nil {
		return err
	}

	updated, err := r.FindByID(uint64(todo.ID))

	if err != nil {
		return err
	}

	*todo = *updated

	return nil
}

func (r *TodoRepository) Complete(id uint64) error {
	query := `
		UPDATE todos
		SET completed = TRUE
		WHERE id = ?
	`

	_, err := config.DB.Exec(query, id)

	if err != nil {
		return err
	}

	_, err = r.FindByID(id)

	return err
}

func (r *TodoRepository) Delete(id uint64) error {
	result, err := config.DB.Exec(
		"DELETE FROM todos WHERE id = ?",
		id,
	)

	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
