package models

import "github.com/gofrs/uuid"

type Role struct {
	ID   uuid.UUID `json:"id" gorm:"primaryKey"`
	Name string    `json:"name" gorm:"unique;not null"`
}

type UserRole struct {
	UserID uuid.UUID `json:"user_id" gorm:"primaryKey"`
	RoleID uuid.UUID `json:"role_id" gorm:"primaryKey"`
}
