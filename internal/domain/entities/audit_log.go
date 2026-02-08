package entities

import (
	"time"

	"gorm.io/datatypes"
)

type AuditLog struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    *uint          `json:"user_id"` // NULL jika action oleh sistem
	Action    string         `gorm:"not null" json:"action"`
	TableName string         `gorm:"not null" json:"table_name"`
	RecordID  uint           `gorm:"not null" json:"record_id"`
	OldValues datatypes.JSON `json:"old_values,omitempty"`
	NewValues datatypes.JSON `json:"new_values,omitempty"`
	IPAddress string         `json:"ip_address,omitempty"`
	UserAgent string         `json:"user_agent,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

type RateLimit struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	IPAddress    string    `gorm:"not null" json:"ip_address"`
	Endpoint     string    `gorm:"not null" json:"endpoint"`
	RequestCount int       `gorm:"default:1" json:"request_count"`
	LastRequest  time.Time `json:"last_request"`
}
