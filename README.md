

# Chat API

REST API для управления чатами и сообщениями.  
Реализовано в соответствии с тестовым заданием.

## 🚀 Технологии

- **Язык**: Go 1.25
- **База данных**: PostgreSQL
- **ORM**: GORM
- **Миграции**: Goose
- **Тесты**: testify + httptest
- **Контейнеризация**: Docker + docker-compose

## ▶️ Запуск проекта

Убедитесь, что установлены [Docker](https://www.docker.com/).

1. Клонируйте репозиторий:
   ```bash
   git clone <репозиторий>
   cd api-chat
   
2. Запустите приложение:

    ```bash
      docker-compose up --build
    ```

   Сервер будет доступен на http://localhost:8080.

## 🧪 Запуск тестов

   ```bash
       go test ./internal/handlers/ -v
   ```

## 📡 Эндпоинты API

1. Создать чат
    ```bash
      POST /chats
      Content-Type: application/json
    
      {
        "title": "Название чата"
      }
    ```
2. Отправить сообщение в чат
    ```bash
       POST /chats/{id}/messages
       Content-Type: application/json

       {
          "text": "Текст сообщения"
       }
    ```
3. Получить чат и последние N сообщения
    ```bash
       GET /chats/{id}?limit=20
    ```
4. Удалить чат
    ```bash
        DELETE /chats/{id}
    ```
   

## 🗂 Архитектура

Проект разделён на слои:

- handlers — HTTP-обработчики (адаптация JSON ↔ сервис)
- service — бизнес-логика (валидация, координация)
- repository — работа с базой данных через GORM
- models — структуры данных
- migrations — SQL-миграции для goose

## 📦 Структура проекта
```bash
            api-chat/
            ├── cmd/server/           # точка входа
            ├── internal/
            │   ├── handlers/         # HTTP-обработчики
            │   ├── service/          # бизнес-логика
            │   ├── repository/       # работа с БД
            │   └── models/           # структуры данных
            ├── migrations/           # SQL-миграции для goose
            ├── docker-compose.yml
            ├── Dockerfile
            ├── go.mod
            └── README.md
```