package service

import (
	"api-chat/internal/models"
	"api-chat/internal/repository"
	"errors"
	"strings"
)

type MessageService struct {
	chatRepo    *repository.ChatRepository
	messageRepo *repository.MessageRepository
}

func NewMessageService(chatRepo *repository.ChatRepository, messageRepo *repository.MessageRepository) *MessageService {
	return &MessageService{
		chatRepo:    chatRepo,
		messageRepo: messageRepo,
	}
}

func (s *MessageService) CreateMessage(chatID uint, text string) (*models.Message, error) {
	text = strings.TrimSpace(text)
	if text == "" || len(text) > 5000 {
		return nil, errors.New("text must be 1-5000 characters")
	}

	if _, err := s.chatRepo.GetChatByID(chatID); err != nil {
		return nil, errors.New("chat not found")
	}

	msg := &models.Message{
		ChatID: chatID,
		Text:   text,
	}
	if err := s.messageRepo.CreateMessage(msg); err != nil {
		return nil, err
	}
	return msg, nil
}
