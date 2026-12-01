package storage

import "time"

// Favorite stores a user-favorited tool ID.
type Favorite struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ToolID    string    `gorm:"uniqueIndex;not null" json:"toolId"`
	CreatedAt time.Time `json:"createdAt"`
}

// RecentTool tracks recently opened tools.
type RecentTool struct {
	ID     uint      `gorm:"primaryKey" json:"id"`
	ToolID string    `gorm:"uniqueIndex;not null" json:"toolId"`
	UsedAt time.Time `gorm:"index" json:"usedAt"`
}

// Setting stores key-value application settings.
type Setting struct {
	Key       string    `gorm:"primaryKey" json:"key"`
	Value     string    `gorm:"not null" json:"value"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ToolHistory stores local tool execution history when enabled.
type ToolHistory struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ToolID    string    `gorm:"index;not null" json:"toolId"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	CreatedAt time.Time `gorm:"index" json:"createdAt"`
}
