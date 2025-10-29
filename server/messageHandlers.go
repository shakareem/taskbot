package server

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	tgbotapi "github.com/skinass/telegram-bot-api/v5"
)

const (
	TasksCommand = "tasks"
	NewCommand   = "new"
	MyCommand    = "my"
	OwnerCommand = "owner"

	NoTasksResponse = "Нет задач"
)

var (
	AssignCommand   = regexp.MustCompile(`^assign_\d+$`)
	UnassignCommand = regexp.MustCompile(`^unassign_\d+$`)
	ResolveCommand  = regexp.MustCompile(`^resolve_\d+$`)
)

var errBadMessage = errors.New("wrong command")

func (s *BotServer) handleMessage(msg *tgbotapi.Message) error {
	switch cmd := msg.Command(); {
	case cmd == TasksCommand:
		s.handleTasksCommand(msg.Chat)
	case cmd == NewCommand:
		s.handleNewCommand(msg.Chat, msg.Text)
	case cmd == MyCommand:
		s.handleMyCommand(msg.Chat)
	case cmd == OwnerCommand:
		s.handleOwnerCommand(msg.Chat)
	case AssignCommand.MatchString(cmd):
		taskID := getNumSuffix(cmd)
		s.handleAssignCommand(msg.Chat, taskID)
	case UnassignCommand.MatchString(cmd):
		taskID := getNumSuffix(cmd)
		s.handleUnassignCommand(msg.Chat, taskID)
	case ResolveCommand.MatchString(cmd):
		taskID := getNumSuffix(cmd)
		s.handleResolveCommand(msg.Chat, taskID)

	default:
		return errBadMessage
	}

	return nil
}

func (s *BotServer) handleTasksCommand(chat *tgbotapi.Chat) {
	tasks := s.Storage.GetAllTasks()

	if len(tasks) == 0 {
		s.sendMessage(chat.ID, NoTasksResponse)
		return
	}

	var sb strings.Builder
	for _, task := range tasks {
		sb.WriteString(
			fmt.Sprintf("%d. %s by @%s\n", task.ID, task.Text, task.Author.Name),
		)

		if !task.IsAssigned {
			sb.WriteString(
				fmt.Sprintf("/assign_%d\n\n", task.ID),
			)
			continue
		}

		if task.Assignee.ChatID == chat.ID {
			sb.WriteString(
				fmt.Sprintf(
					"assignee: я\n/unassign_%d /resolve_%d\n\n",
					task.ID, task.ID),
			)
		} else {
			sb.WriteString(
				fmt.Sprintf("assignee: @%s\n\n", task.Assignee.Name),
			)
		}

	}

	s.sendMessage(chat.ID, strings.TrimSpace(sb.String()))
}

func (s *BotServer) handleNewCommand(chat *tgbotapi.Chat, msg string) {
	taskText := strings.TrimPrefix(msg, "/new ")
	newTask := s.Storage.AddTask(User{chat.UserName, chat.ID}, taskText)
	response := fmt.Sprintf("Задача \"%s\" создана, id=%d", newTask.Text, newTask.ID)
	s.sendMessage(chat.ID, response)
}

func (s *BotServer) handleMyCommand(chat *tgbotapi.Chat) {
	tasks := s.Storage.GetTasksByAssignee(chat.UserName)
	if len(tasks) == 0 {
		s.sendMessage(chat.ID, NoTasksResponse)
	}

	var sb strings.Builder
	for _, task := range tasks {
		sb.WriteString(
			fmt.Sprintf(
				"%d. %s by @%s\n/unassign_%d /resolve_%d\n\n",
				task.ID, task.Text, task.Author.Name, task.ID, task.ID),
		)
	}

	s.sendMessage(chat.ID, strings.TrimSpace(sb.String()))
}

func (s *BotServer) handleOwnerCommand(chat *tgbotapi.Chat) {
	tasks := s.Storage.GetTasksByAuthor(chat.UserName)
	if len(tasks) == 0 {
		s.sendMessage(chat.ID, NoTasksResponse)
	}

	var sb strings.Builder
	for _, task := range tasks {
		sb.WriteString(
			fmt.Sprintf(
				"%d. %s by @%s\n/assign_%d\n\n",
				task.ID, task.Text, task.Author.Name, task.ID),
		)
	}

	s.sendMessage(chat.ID, strings.TrimSpace(sb.String()))
}

func (s *BotServer) handleAssignCommand(chat *tgbotapi.Chat, taskID uint64) {
	taskText, author, prevAssignee, err := s.Storage.AssignTaskTo(taskID, User{chat.UserName, chat.ID})
	if errors.Is(err, ErrTaskNotFound) {
		s.sendMessage(chat.ID, fmt.Sprintf("Нет задачи с id=%d", taskID))
	}

	s.sendMessage(chat.ID, fmt.Sprintf("Задача \"%s\" назначена на вас", taskText))

	s.sendMessage(
		author.ChatID,
		fmt.Sprintf("Задача \"%s\" назначена на @%s", taskText, chat.UserName),
	)

	if prevAssignee != (User{}) {
		s.sendMessage(
			prevAssignee.ChatID,
			fmt.Sprintf("Задача \"%s\" назначена на @%s", taskText, chat.UserName),
		)
	}
}

func (s *BotServer) handleUnassignCommand(chat *tgbotapi.Chat, taskID uint64) {
	taskText, author, err := s.Storage.UnassignTask(taskID, User{chat.UserName, chat.ID})
	if errors.Is(err, ErrTaskNotFound) {
		s.sendMessage(chat.ID, fmt.Sprintf("Нет задачи с id=%d", taskID))
	}

	if errors.Is(err, ErrBadAssignee) {
		s.sendMessage(chat.ID, "Задача не на вас")
	}

	s.sendMessage(chat.ID, "Принято")
	s.sendMessage(author.ChatID, fmt.Sprintf(
		"Задача \"%s\" осталась без исполнителя", taskText,
	))
}

func (s *BotServer) handleResolveCommand(chat *tgbotapi.Chat, taskID uint64) {
	taskText, author, err := s.Storage.ResolveTask(taskID, User{chat.UserName, chat.ID})
	if errors.Is(err, ErrTaskNotFound) {
		s.sendMessage(chat.ID, fmt.Sprintf("Нет задачи с id=%d", taskID))
	}

	s.sendMessage(chat.ID, fmt.Sprintf(
		"Задача \"%s\" выполнена", taskText,
	))
	s.sendMessage(author.ChatID, fmt.Sprintf(
		"Задача \"%s\" выполнена @%s", taskText, chat.UserName,
	))
}

func getNumSuffix(s string) uint64 {
	stringNum := strings.Split(s, "_")[1]
	num, _ := strconv.Atoi(stringNum)
	return uint64(num)
}
