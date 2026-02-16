package main

import "time"

type User struct {
	ID         uint `gorm:"primaryKey"`
	TelegramID int64
	Role       string
	Name       string
}

type Request struct {
	ID          uint `gorm:"primaryKey"`
	ClientID    uint
	Client      User
	Device      string
	Description string
	Status      string
	Master      string
	Price       float64
	CreatedAt   time.Time
}
