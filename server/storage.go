package server

import (
	"fmt"
	"slices"
)

type Task struct {
	ID         uint64
	IsAssigned bool
	Assignee   string
	Author     string
	Text       string
}

type Storage interface {
	AddTask(author, text string)
	AssignTaskTo(ID uint64, assignee string) error
	UnassignTask(ID uint64) error
	GetTasksByAuthor(author string) []Task
	GetTasksByAssignee(assignee string) []Task
}

type InMemoryStorage struct {
	nextID uint64
	Tasks  []Task
}

func NewInMemoryStorage() *InMemoryStorage {
	return &InMemoryStorage{1, []Task{}}
}

func (s *InMemoryStorage) AddTask(author, text string) {
	s.Tasks = append(s.Tasks, Task{
		ID:         s.nextID,
		IsAssigned: false,
		Assignee:   "",
		Author:     author,
		Text:       text,
	})
	s.nextID++
}

func (s *InMemoryStorage) AssignTaskTo(ID uint64, assignee string) error {
	i := slices.IndexFunc(s.Tasks, func(t Task) bool {
		return t.ID == ID
	})

	if i == -1 {
		return fmt.Errorf("Task with ID %d not found", ID)
	}

	s.Tasks[i].Assignee = assignee
	s.Tasks[i].IsAssigned = true

	return nil
}

func (s *InMemoryStorage) UnassignTask(ID uint64) error {
	i := slices.IndexFunc(s.Tasks, func(t Task) bool {
		return t.ID == ID
	})

	if i == -1 {
		return fmt.Errorf("Task with ID %d not found", ID)
	}

	s.Tasks[i].Assignee = ""
	s.Tasks[i].IsAssigned = false

	return nil
}

func (s *InMemoryStorage) GetTasksByAuthor(author string) []Task {
	result := []Task{}
	for _, t := range s.Tasks {
		if t.Author == author {
			result = append(result, t)
		}
	}
	return result
}

func (s *InMemoryStorage) GetTasksByAssignee(assignee string) []Task {
	result := []Task{}
	for _, t := range s.Tasks {
		if t.Assignee == assignee {
			result = append(result, t)
		}
	}
	return result
}
