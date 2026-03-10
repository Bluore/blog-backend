package model

import (
	"time"

	"github.com/google/uuid"
)

type ItemType string

const (
	ItemTypeText  ItemType = "text"
	ItemTypeImage ItemType = "image"
	ItemTypeFile  ItemType = "file"
)

type ClipboardItem struct {
	ID        string    `gorm:"type:varchar(36);primaryKey" json:"id"`
	Seed      string    `gorm:"type:varchar(255);not null;default:public;index" json:"seed"`
	Type      ItemType  `gorm:"type:enum('text','image','file');not null" json:"type"`
	Content   string    `gorm:"type:text" json:"content"`
	Filename  string    `gorm:"type:varchar(255)" json:"filename,omitempty"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
}

func (ClipboardItem) TableName() string {
	return "clipboard_items"
}

func NewClipboardItem(seed string, itemType ItemType, content string, filename string) *ClipboardItem {
	return &ClipboardItem{
		ID:        uuid.New().String(),
		Seed:      seed,
		Type:      itemType,
		Content:   content,
		Filename:  filename,
		CreatedAt: time.Now(),
	}
}
