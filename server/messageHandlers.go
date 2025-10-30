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
	HelpCommand  = "help"
	StartCommand = "start"

	NoTasksResponse = "Нет задач"
)

var (
	AssignCommand   = regexp.MustCompile(`^assign_\d+$`)
	UnassignCommand = regexp.MustCompile(`^unassign_\d+$`)
	ResolveCommand  = regexp.MustCompile(`^resolve_\d+$`)
)

func (s *BotServer) handleMessage(msg *tgbotapi.Message) {
	switch cmd := msg.Command(); {
	case cmd == HelpCommand, cmd == StartCommand:
		s.handleHelpCommand(msg.Chat)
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
		s.sendMessage(msg.Chat.ID, "Неверная команда")
		s.handleHelpCommand(msg.Chat)
	}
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
	prevTask, err := s.Storage.AssignTaskTo(taskID, User{chat.UserName, chat.ID})
	if errors.Is(err, ErrTaskNotFound) {
		s.sendMessage(chat.ID, fmt.Sprintf("Нет задачи с id=%d", taskID))
	}

	s.sendMessage(chat.ID, fmt.Sprintf("Задача \"%s\" назначена на вас", prevTask.Text))

	if chat.ID != prevTask.Author.ChatID && !prevTask.IsAssigned {
		s.sendMessage(
			prevTask.Author.ChatID,
			fmt.Sprintf("Задача \"%s\" назначена на @%s", prevTask.Text, chat.UserName),
		)
	}

	prevAssignee := prevTask.Assignee
	if prevAssignee != (User{}) {
		s.sendMessage(
			prevAssignee.ChatID,
			fmt.Sprintf("Задача \"%s\" назначена на @%s", prevTask.Text, chat.UserName),
		)
	}
}

func (s *BotServer) handleUnassignCommand(chat *tgbotapi.Chat, taskID uint64) {
	task, err := s.Storage.UnassignTask(taskID, User{chat.UserName, chat.ID})
	if errors.Is(err, ErrTaskNotFound) {
		s.sendMessage(chat.ID, fmt.Sprintf("Нет задачи с id=%d", taskID))
	}

	if errors.Is(err, ErrBadAssignee) {
		s.sendMessage(chat.ID, "Задача не на вас")
		return
	}

	s.sendMessage(chat.ID, "Принято")
	s.sendMessage(task.Author.ChatID, fmt.Sprintf(
		"Задача \"%s\" осталась без исполнителя", task.Text,
	))
}

func (s *BotServer) handleResolveCommand(chat *tgbotapi.Chat, taskID uint64) {
	task, err := s.Storage.ResolveTask(taskID, User{chat.UserName, chat.ID})
	if errors.Is(err, ErrTaskNotFound) {
		s.sendMessage(chat.ID, fmt.Sprintf("Нет задачи с id=%d", taskID))
	}

	s.sendMessage(chat.ID, fmt.Sprintf(
		"Задача \"%s\" выполнена", task.Text,
	))

	if chat.ID != task.Author.ChatID {
		s.sendMessage(task.Author.ChatID, fmt.Sprintf(
			"Задача \"%s\" выполнена @%s", task.Text, chat.UserName,
		))
	}
}

func (s *BotServer) handleHelpCommand(chat *tgbotapi.Chat) {
	helpText := `Доступные команды:
/help - показать это сообщение
/tasks - показать список всех задач
/new <текст задачи> - создать новую задачу
/my - показать задачи, назначенные на меня
/owner - показать задачи, созданные мной

Команды для управления задачами:
/assign_N - назначить задачу с ID=N на себя
/unassign_N - снять с себя задачу с ID=N
/resolve_N - отметить задачу с ID=N как выполненную`

	s.sendMessage(chat.ID, helpText)
}

func getNumSuffix(s string) uint64 {
	stringNum := strings.Split(s, "_")[1]
	num, _ := strconv.Atoi(stringNum)
	return uint64(num)
}
