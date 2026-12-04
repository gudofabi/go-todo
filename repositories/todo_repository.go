package repositories

import (
	"database/sql"

	"go-todo/config"
	"go-todo/models"
)

type TodoRepository struct{}

func (r *TodoRepository) FindAll() ([]models.Todo, error) {
	query := `
		SELECT id, title, description, completed,
		       created_at, updated_at
		FROM todos
		ORDER BY id DESC
	`

	rows, err := config.DB.Query(query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	todos := make([]models.Todo, 0)

	for rows.Next() {
		var todo models.Todo

		err := rows.Scan(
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

		todos = append(todos, todo)
	}

	return todos, rows.Err()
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
