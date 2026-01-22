package models

import "time"

type Chat struct {
	ID        uint      `gorm:"primary_key" json:"id"`
	Title     string    `gorm:"not null;check:TitleCheck" json:"title"`
	CreatedAt time.Time `json:"created_at"`
}

type Message struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ChatID    uint      `gorm:"not null" json:"chat_id"`
	Text      string    `gorm:"not null;check:TextCheck" json:"text"`
	CreatedAt time.Time `json:"created_at"`
}
