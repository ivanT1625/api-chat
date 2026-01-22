package handlers

import (
	"api-chat/internal/models"
	"api-chat/internal/service"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
)

type ChatHandler struct {
	chatService service.ChatServiceInterface
	logger      *slog.Logger
}

func NewChatHandler(chatService service.ChatServiceInterface, logger *slog.Logger) *ChatHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &ChatHandler{
		chatService: chatService,
		logger:      logger,
	}
}

func (h *ChatHandler) CreateChat(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("Received request to create chat")

	var req struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Failed to decode JSON", "error", err)
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	chat, err := h.chatService.CreateChat(req.Title)
	if err != nil {
		h.logger.Error("Failed to create chat", "title", req.Title, "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.logger.Info("Chat created successfully", "chat_id", chat.ID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(chat)
}

func (h *ChatHandler) GetChat(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id") // Go 1.22+ (или используйте mux/chi, если ниже)
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid chat ID", http.StatusBadRequest)
		return
	}

	limit := 20
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	chat, messages, err := h.chatService.GetChatWithMessages(uint(id), limit)
	if err != nil {
		http.Error(w, "chat not found", http.StatusNotFound)
		return
	}

	response := struct {
		Chat     *models.Chat     `json:"chat"`
		Messages []models.Message `json:"messages"`
	}{
		Chat:     chat,
		Messages: messages,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *ChatHandler) DeleteChat(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid chat ID", http.StatusBadRequest)
		return
	}

	if err := h.chatService.DeleteChat(uint(id)); err != nil {
		http.Error(w, "chat not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
