package handlers

import (
	"api-chat/internal/service"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
)

type MessageHandler struct {
	messageService *service.MessageService
	logger         *slog.Logger
}

func NewMessageHandler(messageService *service.MessageService, logger *slog.Logger) *MessageHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &MessageHandler{
		messageService: messageService,
		logger:         logger,
	}
}

func (h *MessageHandler) CreateMessage(w http.ResponseWriter, r *http.Request) {
	// Извлекаем ID чата из URL
	idStr := r.PathValue("id") // Требует Go 1.22+
	chatID, err := strconv.Atoi(idStr)
	if err != nil {
		h.logger.Warn("Invalid chat ID in URL", "id", idStr)
		http.Error(w, "invalid chat ID", http.StatusBadRequest)
		return
	}

	var req struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Failed to decode JSON", "error", err)
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	message, err := h.messageService.CreateMessage(uint(chatID), req.Text)
	if err != nil {
		if err.Error() == "chat not found" {
			h.logger.Warn("Chat not found", "chat_id", chatID)
			http.Error(w, "chat not found", http.StatusNotFound)
		} else {
			h.logger.Error("Failed to create message", "chat_id", chatID, "error", err)
			http.Error(w, err.Error(), http.StatusBadRequest)
		}
		return
	}

	h.logger.Info("Message created successfully", "message_id", message.ID, "chat_id", message.ChatID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(message)
}
