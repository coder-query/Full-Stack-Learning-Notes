package main

import (
	"errors"
	"sync"
)

type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

type TodoService struct {
	todos  []Todo
	nextID int
	mu     sync.RWMutex
}

func NewTodoService() *TodoService {
	return &TodoService{
		todos:  []Todo{},
		nextID: 1,
	}
}

func (t *TodoService) GetAll() []Todo {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.todos
}

func (t *TodoService) Add(title string) (*Todo, error) {
	if title == "" {
		return nil, errors.New("title cannot be empty")
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	todo := Todo{
		ID:        t.nextID,
		Title:     title,
		Completed: false,
	}
	t.todos = append(t.todos, todo)
	t.nextID++

	return &todo, nil
}

func (t *TodoService) Toggle(id int) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	for i := range t.todos {
		if t.todos[i].ID == id {
			t.todos[i].Completed = !t.todos[i].Completed
			return nil
		}
	}
	return errors.New("todo not found")
}

func (t *TodoService) Delete(id int) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	for i, todo := range t.todos {
		if todo.ID == id {
			t.todos = append(t.todos[:i], t.todos[i+1:]...)
			return nil
		}
	}
	return errors.New("todo not found")
}
