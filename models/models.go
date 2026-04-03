package models

import "time"

type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Username  string    `gorm:"uniqueIndex;size:50" json:"username"`
	Password  string    `gorm:"size:255" json:"-"`
	Nickname  string    `gorm:"size:50" json:"nickname"`
	CreatedAt time.Time `json:"created_at"`
}

type Account struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index" json:"user_id"`
	Name      string    `gorm:"size:50" json:"name"`
	Icon      string    `gorm:"size:50;default:wallet" json:"icon"`
	Color     string    `gorm:"size:20;default:#2563EB" json:"color"`
	CreatedAt time.Time `json:"created_at"`
}

type Category struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	UserID    uint   `gorm:"index;default:0" json:"user_id"`
	Name      string `gorm:"size:50" json:"name"`
	Icon      string `gorm:"size:50" json:"icon"`
	Color     string `gorm:"size:20" json:"color"`
	Type      string `gorm:"size:10;default:expense" json:"type"`
	IsDefault bool   `gorm:"default:false" json:"is_default"`
	SortOrder int    `gorm:"default:0" json:"sort_order"`
}

type Transaction struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"index" json:"user_id"`
	AccountID  uint      `gorm:"index" json:"account_id"`
	CategoryID uint      `gorm:"index" json:"category_id"`
	Amount     int64     `gorm:"type:int" json:"amount"`
	Type       string    `gorm:"size:10" json:"type"`
	Note       string    `gorm:"size:500" json:"note"`
	Date       string    `gorm:"size:10;index" json:"date"`
	TagIDs     string    `gorm:"size:500" json:"tag_ids"`
	CreatedAt  time.Time `json:"created_at"`
}

type Budget struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index" json:"user_id"`
	AccountID uint      `gorm:"index" json:"account_id"`
	Month     string    `gorm:"size:7;index" json:"month"`
	Amount    int64     `gorm:"type:int" json:"amount"`
	CreatedAt time.Time `json:"created_at"`
}

type BudgetCategory struct {
	ID         uint  `gorm:"primaryKey" json:"id"`
	BudgetID   uint  `gorm:"index" json:"budget_id"`
	CategoryID uint  `gorm:"index" json:"category_id"`
	Amount     int64 `gorm:"type:int" json:"amount"`
}

type Tag struct {
	ID     uint   `gorm:"primaryKey" json:"id"`
	UserID uint   `gorm:"index" json:"user_id"`
	Name   string `gorm:"size:50" json:"name"`
	Color  string `gorm:"size:20" json:"color"`
}

type Reimbursement struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"index" json:"user_id"`
	Amount     int64     `gorm:"type:int" json:"amount"`
	CategoryID uint      `gorm:"index" json:"category_id"`
	Note       string    `gorm:"size:500" json:"note"`
	Status     string    `gorm:"size:20;default:pending" json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
