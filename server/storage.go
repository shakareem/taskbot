package server

import (
	"errors"
	"slices"
)

type Task struct {
	ID         uint64
	IsAssigned bool
	Assignee   User
	Author     User
	Text       string
}

type User struct {
	Name   string
	ChatID int64
}

type Storage interface {
	GetAllTasks() []Task
	AddTask(author User, text string) Task
	AssignTaskTo(taskID uint64, assignee User) (Task, error)
	UnassignTask(taskID uint64, user User) (Task, error)
	ResolveTask(taskID uint64, user User) (Task, error)
	GetTasksByAuthor(author string) []Task
	GetTasksByAssignee(assignee string) []Task
}

type InMemoryStorage struct {
	nextID uint64
	Tasks  []Task
}

var (
	ErrTaskNotFound = errors.New("task with such ID not found")
	ErrBadAssignee  = errors.New("wrong assignee for task")
)

func NewInMemoryStorage() *InMemoryStorage {
	return &InMemoryStorage{1, []Task{}}
}

func (s *InMemoryStorage) GetAllTasks() []Task {
	result := make([]Task, len(s.Tasks))
	copy(result, s.Tasks)
	return result
}

func (s *InMemoryStorage) AddTask(author User, text string) Task {
	newTask := Task{
		ID:         s.nextID,
		IsAssigned: false,
		Assignee:   User{},
		Author:     author,
		Text:       text,
	}

	s.Tasks = append(s.Tasks, newTask)
	s.nextID++

	return newTask
}

func (s *InMemoryStorage) AssignTaskTo(ID uint64, assignee User) (Task, error) {
	i := slices.IndexFunc(s.Tasks, func(t Task) bool {
		return t.ID == ID
	})

	if i == -1 {
		return Task{}, ErrTaskNotFound
	}

	prevTask := s.Tasks[i]

	s.Tasks[i].Assignee = assignee
	s.Tasks[i].IsAssigned = true

	return prevTask, nil
}

func (s *InMemoryStorage) UnassignTask(ID uint64, user User) (Task, error) {
	i := slices.IndexFunc(s.Tasks, func(t Task) bool {
		return t.ID == ID
	})

	if i == -1 {
		return Task{}, ErrTaskNotFound
	}

	if s.Tasks[i].Assignee != user {
		return Task{}, ErrBadAssignee
	}

	s.Tasks[i].Assignee = User{}
	s.Tasks[i].IsAssigned = false

	return s.Tasks[i], nil
}

func (s *InMemoryStorage) ResolveTask(ID uint64, user User) (Task, error) {
	i := slices.IndexFunc(s.Tasks, func(t Task) bool {
		return t.ID == ID
	})

	if i == -1 {
		return Task{}, ErrTaskNotFound
	}

	task := s.Tasks[i]

	if i == len(s.Tasks)-1 {
		s.Tasks = s.Tasks[:len(s.Tasks)-1]
	} else {
		s.Tasks = slices.Delete(s.Tasks, i, i+1)
	}

	return task, nil
}

func (s *InMemoryStorage) GetTasksByAuthor(author string) []Task {
	result := []Task{}
	for _, t := range s.Tasks {
		if t.Author.Name == author {
			result = append(result, t)
		}
	}
	return result
}

func (s *InMemoryStorage) GetTasksByAssignee(assignee string) []Task {
	result := []Task{}
	for _, t := range s.Tasks {
		if t.Assignee.Name == assignee {
			result = append(result, t)
		}
	}
	return result
}
