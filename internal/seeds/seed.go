package seeds

import (
	"fmt"
	"kb-finance-test/internal/domain/entities"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedData(db *gorm.DB) error {
	// Seed users
	if err := seedUsers(db); err != nil {
		return err
	}

	// Seed customers
	if err := seedCustomers(db); err != nil {
		return err
	}

	// Seed customer limits
	if err := seedCustomerLimits(db); err != nil {
		return err
	}

	// Seed transactions
	if err := seedTransactions(db); err != nil {
		return err
	}

	fmt.Println("✅ Seed data completed successfully")
	return nil
}

func seedUsers(db *gorm.DB) error {
	users := []entities.User{
		{
			Username:     "admin",
			Email:        "admin@xyzfinance.com",
			PasswordHash: hashPassword("Admin123!"),
			Role:         entities.UserRoleAdmin,
			IsActive:     true,
		},
		{
			Username:     "staff1",
			Email:        "staff1@xyzfinance.com",
			PasswordHash: hashPassword("Staff123!"),
			Role:         entities.UserRoleStaff,
			IsActive:     true,
		},
		{
			Username:     "dealer1",
			Email:        "dealer1@xyzpartner.com",
			PasswordHash: hashPassword("Dealer123!"),
			Role:         entities.UserRoleDealer,
			IsActive:     true,
		},
	}

	for _, user := range users {
		if err := db.FirstOrCreate(&user, "username = ?", user.Username).Error; err != nil {
			return err
		}
	}

	fmt.Println("✅ Users seeded")
	return nil
}

func seedCustomers(db *gorm.DB) error {
	customers := []entities.Customer{
		{
			NIK:            "3201010101010001",
			FullName:       "Budi Santoso",
			LegalName:      "BUDI SANTOSO",
			BirthPlace:     "Jakarta",
			BirthDate:      time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
			Salary:         10000000,
			KTPPhotoURL:    "https://storage.xyzfinance.com/ktp/budi.jpg",
			SelfiePhotoURL: "https://storage.xyzfinance.com/selfie/budi.jpg",
			IsActive:       true,
		},
		{
			NIK:            "3201010101010002",
			FullName:       "Annisa Putri",
			LegalName:      "ANNISA PUTRI",
			BirthPlace:     "Bandung",
			BirthDate:      time.Date(1992, 5, 15, 0, 0, 0, 0, time.UTC),
			Salary:         15000000,
			KTPPhotoURL:    "https://storage.xyzfinance.com/ktp/annisa.jpg",
			SelfiePhotoURL: "https://storage.xyzfinance.com/selfie/annisa.jpg",
			IsActive:       true,
		},
		{
			NIK:            "3201010101010003",
			FullName:       "Rudi Hermawan",
			LegalName:      "RUDI HERMAWAN",
			BirthPlace:     "Surabaya",
			BirthDate:      time.Date(1988, 8, 20, 0, 0, 0, 0, time.UTC),
			Salary:         8000000,
			KTPPhotoURL:    "https://storage.xyzfinance.com/ktp/rudi.jpg",
			SelfiePhotoURL: "https://storage.xyzfinance.com/selfie/rudi.jpg",
			IsActive:       true,
		},
	}

	for _, customer := range customers {
		if err := db.FirstOrCreate(&customer, "nik = ?", customer.NIK).Error; err != nil {
			return err
		}
	}

	fmt.Println("✅ Customers seeded")
	return nil
}

func seedCustomerLimits(db *gorm.DB) error {
	// Get customer IDs
	var customers []entities.Customer
	if err := db.Find(&customers).Error; err != nil {
		return err
	}

	limits := []entities.CustomerLimit{
		// Budi Santoso
		{CustomerID: customers[0].ID, Tenor: 1, LimitAmount: 100000, UsedAmount: 0},
		{CustomerID: customers[0].ID, Tenor: 2, LimitAmount: 200000, UsedAmount: 0},
		{CustomerID: customers[0].ID, Tenor: 3, LimitAmount: 500000, UsedAmount: 0},
		{CustomerID: customers[0].ID, Tenor: 6, LimitAmount: 700000, UsedAmount: 0},

		// Annisa Putri
		{CustomerID: customers[1].ID, Tenor: 1, LimitAmount: 1000000, UsedAmount: 0},
		{CustomerID: customers[1].ID, Tenor: 2, LimitAmount: 1200000, UsedAmount: 0},
		{CustomerID: customers[1].ID, Tenor: 3, LimitAmount: 1500000, UsedAmount: 0},
		{CustomerID: customers[1].ID, Tenor: 6, LimitAmount: 2000000, UsedAmount: 0},

		// Rudi Hermawan
		{CustomerID: customers[2].ID, Tenor: 1, LimitAmount: 500000, UsedAmount: 0},
		{CustomerID: customers[2].ID, Tenor: 2, LimitAmount: 800000, UsedAmount: 0},
		{CustomerID: customers[2].ID, Tenor: 3, LimitAmount: 1000000, UsedAmount: 0},
		{CustomerID: customers[2].ID, Tenor: 6, LimitAmount: 1500000, UsedAmount: 0},
	}

	for _, limit := range limits {
		if err := db.FirstOrCreate(&limit,
			"customer_id = ? AND tenor = ?",
			limit.CustomerID, limit.Tenor).Error; err != nil {
			return err
		}
	}

	fmt.Println("✅ Customer limits seeded")
	return nil
}

func seedTransactions(db *gorm.DB) error {
	// Get customer IDs
	var customers []entities.Customer
	if err := db.Find(&customers).Error; err != nil {
		return err
	}

	transactions := []entities.Transaction{
		{
			ContractNumber:    "CNTR-20240115-000001",
			CustomerID:        customers[0].ID,
			Tenor:             3,
			OTR:               300000,
			AdminFee:          50000,
			InstallmentAmount: 116666.67,
			InterestAmount:    10000,
			AssetName:         "TV LED 55 inch",
			TransactionType:   entities.TransactionTypeEcommerce,
			Status:            entities.TransactionStatusApproved,
			CreatedBy:         uintPtr(1),
			ApprovedBy:        uintPtr(1),
		},
		{
			ContractNumber:    "CNTR-20240115-000002",
			CustomerID:        customers[1].ID,
			Tenor:             6,
			OTR:               1500000,
			AdminFee:          100000,
			InstallmentAmount: 266666.67,
			InterestAmount:    25000,
			AssetName:         "Motor Honda Beat",
			TransactionType:   entities.TransactionTypeDealer,
			Status:            entities.TransactionStatusCompleted,
			CreatedBy:         uintPtr(2),
			ApprovedBy:        uintPtr(1),
		},
	}

	for _, transaction := range transactions {
		if err := db.FirstOrCreate(&transaction,
			"contract_number = ?", transaction.ContractNumber).Error; err != nil {
			return err
		}
	}

	fmt.Println("✅ Transactions seeded")
	return nil
}

func hashPassword(password string) string {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		panic("Failed to hash password")
	}
	return string(hash)
}

func uintPtr(i uint) *uint {
	return &i
}
