package services

import (
	"errors"
	"strings"
	"unicode/utf8"

	"go-todo/models"
	"go-todo/repositories"
)

type TodoService struct {
	repository repositories.TodoRepository
}

func (s *TodoService) FindAll() ([]models.Todo, error) {
	return s.repository.FindAll()
}

func (s *TodoService) FindByID(
	id uint64,
) (*models.Todo, error) {
	return s.repository.FindByID(id)
}

func (s *TodoService) Create(
	title string,
	description *string,
) (*models.Todo, error) {
	title = strings.TrimSpace(title)

	if err := validateTitle(title); err != nil {
		return nil, err
	}

	todo := &models.Todo{
		Title:       title,
		Description: description,
		Completed:   false,
	}

	if err := s.repository.Create(todo); err != nil {
		return nil, err
	}

	return todo, nil
}

func (s *TodoService) Update(
	id uint64,
	title string,
	description *string,
	completed bool,
) (*models.Todo, error) {
	title = strings.TrimSpace(title)

	if err := validateTitle(title); err != nil {
		return nil, err
	}

	todo := &models.Todo{
		ID:          id,
		Title:       title,
		Description: description,
		Completed:   completed,
	}

	if err := s.repository.Update(todo); err != nil {
		return nil, err
	}

	return todo, nil
}

func (s *TodoService) Complete(id uint64) error {
	return s.repository.Complete(id)
}

func (s *TodoService) Delete(id uint64) error {
	return s.repository.Delete(id)
}

func validateTitle(title string) error {
	if title == "" {
		return errors.New("title is required")
	}

	if utf8.RuneCountInString(title) > 255 {
		return errors.New("title exceeds 255 characters")
	}

	return nil
}
