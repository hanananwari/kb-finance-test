package entities

import (
	"time"

	"gorm.io/gorm"
)

type TransactionType string

const (
	TransactionTypeEcommerce TransactionType = "ecommerce"
	TransactionTypeWeb       TransactionType = "web"
	TransactionTypeDealer    TransactionType = "dealer"
)

type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "pending"
	TransactionStatusApproved  TransactionStatus = "approved"
	TransactionStatusRejected  TransactionStatus = "rejected"
	TransactionStatusCompleted TransactionStatus = "completed"
)

type Transaction struct {
	ID                uint              `gorm:"primaryKey" json:"id"`
	ContractNumber    string            `gorm:"uniqueIndex;not null" json:"contract_number"`
	CustomerID        uint              `gorm:"not null;index" json:"customer_id"`
	Tenor             int               `gorm:"not null" json:"tenor"`
	OTR               float64           `gorm:"type:decimal(15,2);not null" json:"otr"`
	AdminFee          float64           `gorm:"type:decimal(15,2);not null" json:"admin_fee"`
	InstallmentAmount float64           `gorm:"type:decimal(15,2);not null" json:"installment_amount"`
	InterestAmount    float64           `gorm:"type:decimal(15,2);not null" json:"interest_amount"`
	AssetName         string            `gorm:"not null" json:"asset_name"`
	TransactionType   TransactionType   `gorm:"type:ENUM('ecommerce','web','dealer');not null" json:"transaction_type"`
	Status            TransactionStatus `gorm:"type:ENUM('pending','approved','rejected','completed');default:'pending'" json:"status"`
	TotalAmount       float64           `gorm:"type:decimal(15,2);->;generated" json:"total_amount"`
	CreatedBy         *uint             `json:"created_by"`
	ApprovedBy        *uint             `json:"approved_by"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
	DeletedAt         gorm.DeletedAt    `gorm:"index" json:"deleted_at,omitempty"`

	// Relations
	Customer Customer `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
	Creator  User     `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
	Approver User     `gorm:"foreignKey:ApprovedBy" json:"approver,omitempty"`
}

// BeforeCreate hook to calculate total amount
func (t *Transaction) BeforeCreate(tx *gorm.DB) error {
	t.TotalAmount = t.OTR + t.AdminFee
	return nil
}
