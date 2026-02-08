package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/glenn-brown/golang-pkg-pcre/src/pkg/pcre"
)

// Validator functions
func ValidateEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

func ValidatePhone(phone string) bool {
	// Indonesian phone number validation
	re := regexp.MustCompile(`^(\+62|62|0)8[1-9][0-9]{6,9}$`)
	return re.MatchString(phone)
}

func ValidateNIK(nik string) bool {
	// Indonesian NIK validation (16 digits)
	re := regexp.MustCompile(`^[0-9]{16}$`)
	return re.MatchString(nik)
}

func validatePassword(password string) bool {
	re := pcre.MustCompile(`^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[@$!%*?&])[A-Za-z\d@$!%*?&]{8,}$`, 0)
	return re.MatcherString(password, 0).Matches()
}

// String utilities
func GenerateRandomString(length int) string {
	bytes := make([]byte, length)
	_, err := rand.Read(bytes)
	if err != nil {
		panic(err)
	}
	return hex.EncodeToString(bytes)
}

func GenerateContractNumber(prefix string) string {
	timestamp := time.Now().UnixNano() / 1000000
	return fmt.Sprintf("%s-%d", prefix, timestamp)
}

func GenerateTransactionID() string {
	return fmt.Sprintf("TXN-%s-%s",
		time.Now().Format("20060102"),
		GenerateRandomString(6))
}

// Currency utilities
func FormatCurrency(amount float64) string {
	return fmt.Sprintf("Rp %,.2f", amount)
}

func ParseCurrency(currencyStr string) (float64, error) {
	// Remove non-numeric characters except dot and comma
	re := regexp.MustCompile(`[^\d.,]`)
	cleaned := re.ReplaceAllString(currencyStr, "")

	// Handle thousand separators
	cleaned = strings.ReplaceAll(cleaned, ",", "")

	// Parse to float
	return strconv.ParseFloat(cleaned, 64)
}

// Date utilities
func ParseDate(dateStr string) (time.Time, error) {
	formats := []string{
		"2006-01-02",
		"02/01/2006",
		"02-01-2006",
		time.RFC3339,
	}

	for _, format := range formats {
		if t, err := time.Parse(format, dateStr); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse date: %s", dateStr)
}

func CalculateAge(birthDate time.Time) int {
	now := time.Now()
	years := now.Year() - birthDate.Year()

	if now.Month() < birthDate.Month() ||
		(now.Month() == birthDate.Month() && now.Day() < birthDate.Day()) {
		years--
	}

	return years
}

// Sanitization
func SanitizeInput(input string) string {
	// Remove potentially dangerous characters
	re := regexp.MustCompile(`[<>"'&]`)
	return re.ReplaceAllString(input, "")
}

// Error utilities
func WrapError(err error, message string) error {
	return fmt.Errorf("%s: %w", message, err)
}

// Pagination
type Pagination struct {
	Page     int `json:"page" form:"page,default=1"`
	PageSize int `json:"page_size" form:"page_size,default=10"`
}

func (p Pagination) GetOffset() int {
	return (p.Page - 1) * p.PageSize
}

func (p Pagination) GetLimit() int {
	return p.PageSize
}
