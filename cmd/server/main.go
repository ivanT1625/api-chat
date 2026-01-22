package main

import (
	"api-chat/internal/handlers"
	"api-chat/internal/repository"
	"api-chat/internal/service"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	dsn := "host=db user=user password=pass dbname=chatdb port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database")
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	// Репозитории
	chatRepo := repository.NewChatRepository(db)
	msgRepo := repository.NewMessageRepository(db)

	// Сервисы
	chatService := service.NewChatService(chatRepo, msgRepo)
	msgService := service.NewMessageService(chatRepo, msgRepo)

	// Хендлеры
	chatHandler := handlers.NewChatHandler(chatService, logger)
	msgHandler := handlers.NewMessageHandler(msgService, logger)

	// Роуты
	mux := http.NewServeMux()
	mux.HandleFunc("POST /chats", chatHandler.CreateChat)
	mux.HandleFunc("GET /chats/{id}", chatHandler.GetChat)
	mux.HandleFunc("DELETE /chats/{id}", chatHandler.DeleteChat)
	mux.HandleFunc("POST /chats/{id}/messages", msgHandler.CreateMessage)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Println("Server starting on :8080")
	log.Fatal(srv.ListenAndServe())
}
