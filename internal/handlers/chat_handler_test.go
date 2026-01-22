package handlers

import (
	"api-chat/internal/models"
	"api-chat/internal/service"
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockChatService struct {
	mock.Mock
}

func (m *MockChatService) CreateChat(title string) (*models.Chat, error) {
	args := m.Called(title)
	if chat, ok := args.Get(0).(*models.Chat); ok {
		return chat, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockChatService) GetChatWithMessages(id uint, limit int) (*models.Chat, []models.Message, error) {
	args := m.Called(id, limit)
	chat, _ := args.Get(0).(*models.Chat)
	messages, _ := args.Get(1).([]models.Message)
	return chat, messages, args.Error(2)
}

func (m *MockChatService) DeleteChat(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

// TestCreateChat_Success — успешное создание чата
func TestCreateChat_Success(t *testing.T) {
	// Arrange
	mockService := new(MockChatService)
	logger := slog.Default()

	expectedChat := &models.Chat{ID: 1, Title: "Test Chat"}
	mockService.On("CreateChat", "Test Chat").Return(expectedChat, nil)

	handler := NewChatHandler(mockService, logger)

	reqBody := `{"title":"Test Chat"}`
	req := httptest.NewRequest("POST", "/chats", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	// Act
	handler.CreateChat(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)

	var resp models.Chat
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, uint(1), resp.ID)
	assert.Equal(t, "Test Chat", resp.Title)

	mockService.AssertExpectations(t)
}

// TestCreateChat_InvalidJSON — ошибка при невалидном JSON
func TestCreateChat_InvalidJSON(t *testing.T) {
	mockService := new(MockChatService)
	logger := slog.Default()
	handler := NewChatHandler(mockService, logger)

	req := httptest.NewRequest("POST", "/chats", bytes.NewBufferString(`{invalid}`))
	w := httptest.NewRecorder()

	handler.CreateChat(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	mockService.AssertNotCalled(t, "CreateChat")
}

// TestCreateChat_EmptyTitle — ошибка при пустом title
func TestCreateChat_EmptyTitle(t *testing.T) {
	mockService := new(MockChatService)
	logger := slog.Default()

	mockService.On("CreateChat", "").Return((*models.Chat)(nil), service.ErrInvalidTitle)

	handler := NewChatHandler(mockService, logger)

	reqBody := `{"title":""}`
	req := httptest.NewRequest("POST", "/chats", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	handler.CreateChat(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	mockService.AssertExpectations(t)
}
