package entities

import "time"

// Store represents a store owned by a user
type Store struct {
	Id          string    `json:"id" gorm:"primaryKey"`
	OwnerId     string    `json:"owner_id" gorm:"unique;not null"`
	Owner       User      `json:"owner" gorm:"foreignKey:OwnerId"`
	StoreName   string    `json:"store_name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}
