package middleware

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

// CORS middleware untuk mengizinkan cross-origin requests
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		// List of allowed origins (bisa diubah sesuai kebutuhan)
		allowedOrigins := []string{
			"http://localhost:3000",
			"http://localhost:8080",
			"https://xyzfinance.com",
			"https://www.xyzfinance.com",
		}

		// Default allow semua origin di development
		allowOrigin := "*"

		// Di production, cek apakah origin di-allow
		if c.GetHeader("X-Environment") == "production" {
			for _, allowed := range allowedOrigins {
				if origin == allowed {
					allowOrigin = origin
					break
				}
			}
		}

		c.Writer.Header().Set("Access-Control-Allow-Origin", allowOrigin)
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, Accept, Origin, Cache-Control, X-Requested-With, X-Environment, X-API-Version")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH, HEAD")
		c.Writer.Header().Set("Access-Control-Max-Age", "86400") // 24 jam
		c.Writer.Header().Set("Access-Control-Expose-Headers", "Content-Length, X-Total-Count, X-Page, X-Per-Page, X-Token-Expiry")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// CORSWithConfig middleware dengan konfigurasi yang bisa disesuaikan
func CORSWithConfig(config CORSCfg) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		// Check if origin is allowed
		allowOrigin := ""
		for _, allowed := range config.AllowedOrigins {
			if allowed == "*" || origin == allowed {
				allowOrigin = origin
				break
			}
		}

		// If origin is not in the list, use the first allowed origin or deny
		if allowOrigin == "" && len(config.AllowedOrigins) > 0 {
			if config.AllowedOrigins[0] == "*" {
				allowOrigin = "*"
			} else {
				c.AbortWithStatus(403)
				return
			}
		}

		c.Writer.Header().Set("Access-Control-Allow-Origin", allowOrigin)

		if config.AllowCredentials {
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		}

		if config.AllowedHeaders != "" {
			c.Writer.Header().Set("Access-Control-Allow-Headers", config.AllowedHeaders)
		} else {
			c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, Accept, Origin, Cache-Control, X-Requested-With")
		}

		if config.AllowedMethods != "" {
			c.Writer.Header().Set("Access-Control-Allow-Methods", config.AllowedMethods)
		} else {
			c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH, HEAD")
		}

		if config.MaxAge > 0 {
			c.Writer.Header().Set("Access-Control-Max-Age", fmt.Sprintf("%d", config.MaxAge))
		}

		if config.ExposeHeaders != "" {
			c.Writer.Header().Set("Access-Control-Expose-Headers", config.ExposeHeaders)
		}

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// CORSCfg adalah konfigurasi untuk CORS
type CORSCfg struct {
	AllowedOrigins   []string
	AllowedMethods   string
	AllowedHeaders   string
	ExposeHeaders    string
	AllowCredentials bool
	MaxAge           int
}

// DefaultCORSConfig mengembalikan konfigurasi CORS default
func DefaultCORSConfig() CORSCfg {
	return CORSCfg{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   "GET, POST, PUT, DELETE, PATCH, OPTIONS",
		AllowedHeaders:   "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, Accept, X-Requested-With",
		ExposeHeaders:    "Content-Length",
		AllowCredentials: true,
		MaxAge:           86400,
	}
}
