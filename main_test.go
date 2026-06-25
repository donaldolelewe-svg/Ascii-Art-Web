package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// Test GET request to "/"
func TestHomeHandlerGet(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	homeHandler(w, req)

	res := w.Result()

	if res.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, res.StatusCode)
	}
}

// Test POST request with valid form data
func TestHomeHandlerPostValid(t *testing.T) {
	form := url.Values{}
	form.Add("ascii", "Hello")
	form.Add("fontstyle", "standard")
	form.Add("color", "red")
	//form.Add("alignment", "center")

	req := httptest.NewRequest(
		http.MethodPost,
		"/ascii-art",
		strings.NewReader(form.Encode()),
	)

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	w := httptest.NewRecorder()

	homeHandler(w, req)

	res := w.Result()

	if res.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, res.StatusCode)
	}
}

// Test POST request with missing ascii text
func TestHomeHandlerPostMissingText(t *testing.T) {
	form := url.Values{}
	form.Add("ascii", "")
	form.Add("fontstyle", "standard")

	req := httptest.NewRequest(
		http.MethodPost,
		"/ascii-art",
		strings.NewReader(form.Encode()),
	)

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	w := httptest.NewRecorder()

	homeHandler(w, req)

	res := w.Result()

	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, res.StatusCode)
	}
}

// Test unsupported HTTP method
func TestHomeHandlerInvalidMethod(t *testing.T) {
	req := httptest.NewRequest(http.MethodPut, "/", nil)

	w := httptest.NewRecorder()

	homeHandler(w, req)

	res := w.Result()

	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, res.StatusCode)
	}
}
