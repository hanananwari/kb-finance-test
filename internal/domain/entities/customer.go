package entities

import (
	"time"

	"gorm.io/gorm"
)

type Customer struct {
	ID             uint            `gorm:"primaryKey" json:"id"`
	NIK            string          `gorm:"uniqueIndex;not null" json:"nik"`
	FullName       string          `gorm:"not null" json:"full_name"`
	LegalName      string          `gorm:"not null" json:"legal_name"`
	BirthPlace     string          `gorm:"not null" json:"birth_place"`
	BirthDate      time.Time       `gorm:"not null" json:"birth_date"`
	Salary         float64         `gorm:"type:decimal(15,2);not null" json:"salary"`
	KTPPhotoURL    string          `json:"ktp_photo_url"`
	SelfiePhotoURL string          `json:"selfie_photo_url"`
	IsActive       bool            `gorm:"default:true" json:"is_active"`
	Limits         []CustomerLimit `gorm:"foreignKey:CustomerID" json:"limits,omitempty"`
	Transactions   []Transaction   `gorm:"foreignKey:CustomerID" json:"transactions,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
	DeletedAt      gorm.DeletedAt  `gorm:"index" json:"deleted_at,omitempty"`
}

type CustomerLimit struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	CustomerID      uint      `gorm:"not null;index" json:"customer_id"`
	Tenor           int       `gorm:"not null;check:tenor IN (1,2,3,6)" json:"tenor"`
	LimitAmount     float64   `gorm:"type:decimal(15,2);not null" json:"limit_amount"`
	UsedAmount      float64   `gorm:"type:decimal(15,2);default:0.00" json:"used_amount"`
	RemainingAmount float64   `gorm:"type:decimal(15,2);->;generated" json:"remaining_amount"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// TableName specifies the table name
func (CustomerLimit) TableName() string {
	return "customer_limits"
}
