package middleware

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// SecurityHeaders middleware untuk menambahkan header keamanan
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Writer.Header().Set("X-Content-Type-Options", "nosniff")
		c.Writer.Header().Set("X-Frame-Options", "DENY")
		c.Writer.Header().Set("X-XSS-Protection", "1; mode=block")
		c.Writer.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Writer.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		c.Writer.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline' 'unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https:; font-src 'self' data:; connect-src 'self'")

		c.Next()
	}
}

// SQLInjectionProtection middleware untuk mendeteksi SQL injection
func SQLInjectionProtection() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check query parameters
		for _, values := range c.Request.URL.Query() {
			for _, value := range values {
				if containsSQLInjectionPatterns(value) {
					c.JSON(http.StatusBadRequest, gin.H{
						"error":   "invalid_input",
						"message": "Potential SQL injection detected",
					})
					c.Abort()
					return
				}
			}
		}

		c.Next()
	}
}

func containsSQLInjectionPatterns(input string) bool {
	patterns := []string{
		"--", ";", "'", "\"", "/*", "*/", "@@",
		"char(", "nchar(", "varchar(", "nvarchar(",
		"exec(", "xp_", "sp_", "union select",
		"insert ", "update ", "delete ", "drop ",
		"create ", "alter ", "truncate ",
	}

	input = strings.ToLower(input)
	for _, pattern := range patterns {
		if strings.Contains(input, pattern) {
			return true
		}
	}
	return false
}

// XSSProtection middleware untuk mencegah XSS
func XSSProtection() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Header XSS protection sudah di-set di SecurityHeaders
		c.Next()
	}
}

// InputValidation middleware untuk validasi input
func InputValidation() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Validate content type for JSON requests
		if c.Request.Method == "POST" || c.Request.Method == "PUT" || c.Request.Method == "PATCH" {
			contentType := c.GetHeader("Content-Type")
			if contentType != "" && !strings.Contains(contentType, "application/json") {
				c.JSON(http.StatusUnsupportedMediaType, gin.H{
					"error":   "unsupported_media_type",
					"message": "Content-Type must be application/json",
				})
				c.Abort()
				return
			}
		}

		// Limit request body size (10MB untuk upload file)
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 10<<20) // 10MB

		c.Next()
	}
}

// RateLimiter struct
type rateLimiter struct {
	requests map[string][]time.Time
	mu       sync.RWMutex
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter() *rateLimiter {
	return &rateLimiter{
		requests: make(map[string][]time.Time),
	}
}

// Limit checks if request is allowed
func (rl *rateLimiter) Limit(ip string, limit int, window time.Duration) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()

	// Clean old requests
	if requests, exists := rl.requests[ip]; exists {
		var validRequests []time.Time
		for _, t := range requests {
			if now.Sub(t) <= window {
				validRequests = append(validRequests, t)
			}
		}
		rl.requests[ip] = validRequests

		// Check if limit exceeded
		if len(validRequests) >= limit {
			return false
		}
	}

	// Add new request
	rl.requests[ip] = append(rl.requests[ip], now)
	return true
}

// RateLimitMiddleware creates rate limiting middleware
func RateLimitMiddleware(limit int, window time.Duration) gin.HandlerFunc {
	limiter := NewRateLimiter()

	return func(c *gin.Context) {
		ip := c.ClientIP()

		if !limiter.Limit(ip, limit, window) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":   "too_many_requests",
				"message": "Rate limit exceeded",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
