package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCORS_AllowAllOrigins_Default(t *testing.T) {
	// When CORS_ALLOWED_ORIGINS is not set, all origins should be allowed
	os.Unsetenv("CORS_ALLOWED_ORIGINS")

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(CORS())
	router.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "https://any-origin.com")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	// Should have CORS headers
	acao := w.Header().Get("Access-Control-Allow-Origin")
	if acao == "" {
		t.Error("Expected Access-Control-Allow-Origin header to be set")
	}
}

func TestCORS_AllowAllOrigins_Star(t *testing.T) {
	os.Setenv("CORS_ALLOWED_ORIGINS", "*")
	defer os.Unsetenv("CORS_ALLOWED_ORIGINS")

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(CORS())
	router.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "https://random-site.com")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestCORS_Whitelist_AllowedOrigin(t *testing.T) {
	os.Setenv("CORS_ALLOWED_ORIGINS", "https://allowed.com, https://also-allowed.com")
	defer os.Unsetenv("CORS_ALLOWED_ORIGINS")

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(CORS())
	router.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "https://allowed.com")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	acao := w.Header().Get("Access-Control-Allow-Origin")
	if acao != "https://allowed.com" {
		t.Errorf("Expected Access-Control-Allow-Origin 'https://allowed.com', got '%s'", acao)
	}
}

func TestCORS_Whitelist_BlockedOrigin(t *testing.T) {
	os.Setenv("CORS_ALLOWED_ORIGINS", "https://allowed.com")
	defer os.Unsetenv("CORS_ALLOWED_ORIGINS")

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(CORS())
	router.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "https://evil-site.com")
	router.ServeHTTP(w, req)

	// The request still succeeds (CORS is enforced by the browser),
	// but the Access-Control-Allow-Origin header should NOT match the origin
	acao := w.Header().Get("Access-Control-Allow-Origin")
	if acao == "https://evil-site.com" {
		t.Error("Blocked origin should not appear in Access-Control-Allow-Origin header")
	}
}

func TestCORS_Whitelist_CredentialsHeader(t *testing.T) {
	os.Setenv("CORS_ALLOWED_ORIGINS", "https://trusted.com")
	defer os.Unsetenv("CORS_ALLOWED_ORIGINS")

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(CORS())
	router.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	// Test a cross-origin GET request from a whitelisted origin
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "https://trusted.com")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	// Verify CORS response headers for whitelisted origin
	acao := w.Header().Get("Access-Control-Allow-Origin")
	if acao != "https://trusted.com" {
		t.Errorf("Expected Access-Control-Allow-Origin 'https://trusted.com', got '%s'", acao)
	}

	// Verify credentials header
	acac := w.Header().Get("Access-Control-Allow-Credentials")
	if acac != "true" {
		t.Errorf("Expected Access-Control-Allow-Credentials 'true', got '%s'", acac)
	}
}


