package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHelloHandler_OK(t *testing.T) {
	// AAA: Arrange
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewHelloHandler()
	r.GET("/hello", h.HandleHello)

	req := httptest.NewRequest(http.MethodGet, "/hello", nil)
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d; want %d", w.Code, http.StatusOK)
	}

	ct := w.Header().Get("Content-Type")
	// Gin suele responder "application/json; charset=utf-8"
	if ct == "" || ct[:16] != "application/json" {
		t.Fatalf("content-type = %q; want application/json", ct)
	}

	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON: %v; body=%s", err, w.Body.String())
	}

	msg, ok := got["message"].(string)
	if !ok || msg != "Hello" {
		t.Fatalf("body.message = %#v; want %q", got["message"], "Hello")
	}
}

func TestHelloHandler_NotFound_OnWrongMethod(t *testing.T) {
	// AAA: Arrange
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewHelloHandler()
	// Solo registramos GET; otras methods deben dar 404
	r.GET("/hello", h.HandleHello)

	req := httptest.NewRequest(http.MethodPost, "/hello", nil)
	w := httptest.NewRecorder()

	// AAA: Act
	r.ServeHTTP(w, req)

	// AAA: Assert
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d; want %d (not found)", w.Code, http.StatusNotFound)
	}
}
