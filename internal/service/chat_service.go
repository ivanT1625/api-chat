package service

import (
	"api-chat/internal/models"
	"api-chat/internal/repository"
	"errors"
	"strings"
)

type ChatServiceInterface interface {
	CreateChat(title string) (*models.Chat, error)
	GetChatWithMessages(id uint, limit int) (*models.Chat, []models.Message, error)
	DeleteChat(id uint) error
}

var ErrInvalidTitle = errors.New("title must be 1-200 characters")

type ChatService struct {
	chatRepo    *repository.ChatRepository
	messageRepo *repository.MessageRepository
}

var _ ChatServiceInterface = (*ChatService)(nil)

func NewChatService(chatRepo *repository.ChatRepository, messageRepo *repository.MessageRepository) *ChatService {
	return &ChatService{
		chatRepo:    chatRepo,
		messageRepo: messageRepo,
	}
}

func (s *ChatService) CreateChat(title string) (*models.Chat, error) {
	title = strings.TrimSpace(title)
	if title == "" || len(title) > 200 {
		return nil, ErrInvalidTitle
		//return nil, errors.New("title must be 1-200 characters")
	}

	chat := &models.Chat{Title: title}
	if err := s.chatRepo.CreateChat(chat); err != nil {
		return nil, err
	}
	return chat, nil
}

func (s *ChatService) GetChatWithMessages(chatID uint, limit int) (*models.Chat, []models.Message, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	chat, err := s.chatRepo.GetChatByID(chatID)
	if err != nil {
		return nil, nil, err
	}

	messages, err := s.messageRepo.GetMessagesByChatID(chatID, limit)
	if err != nil {
		return nil, nil, err
	}

	return chat, messages, nil
}

func (s *ChatService) DeleteChat(chatID uint) error {
	return s.chatRepo.DeleteChat(chatID)
}
