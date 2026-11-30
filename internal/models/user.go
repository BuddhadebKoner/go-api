package models

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model // gives you ID, CreatedAt, UpdatedAt, DeletedAt
	Name       string
	Email      string `gorm:"unique"`
	Password   string
}
