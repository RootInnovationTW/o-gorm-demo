package main

import (
    "gorm.io/gorm"
    "time"
)

type User struct {
    gorm.Model
    Username string    `gorm:"uniqueIndex;not null"`
    Password string    `gorm:"not null"`
    Role     string    `gorm:"not null;default:'user'"`
    Sessions []Session
}

type Session struct {
    gorm.Model
    Token   string `gorm:"uniqueIndex;not null"`
    Expires time.Time
    UserID  uint
}
