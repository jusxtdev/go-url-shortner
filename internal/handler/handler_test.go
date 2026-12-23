package handler_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jusxtdev/go-url-shortner/internal/handler"
	"github.com/jusxtdev/go-url-shortner/internal/service"
	"github.com/jusxtdev/go-url-shortner/tests/mocks"
)

func newMockHandler(t *testing.T) (*handler.URLHandler, *mocks.MockUrlRepo) {
	t.Helper()
	testBaseUrl := "http://localhost:8080"
	logger := slog.New(slog.DiscardHandler)
	mockRepo := mocks.NewMockUrlRepo()
	mockService := service.NewUrlService(mockRepo, testBaseUrl, logger)
	mockHandler := handler.NewURLHandler(mockService, logger)

	return mockHandler, mockRepo
}

/* = = = POST /url = = = */
// test whether the POST request to create a short URL returns the expected response (status code)
func TestPOSTLongUrlCreated(t *testing.T) {
	mockHandler, mockRepo := newMockHandler(t)

	// test data
	testUrl := "https://example.com/test"
	payload := struct {
		LongUrl string `json:"long_url"`
	}{
		LongUrl: testUrl,
	}
	body, _ := json.Marshal(payload)

	// store test data in the mock repository
	mockRepo.StoreUrl(testUrl, "shortId")

	// setup request and response recorder
	req := httptest.NewRequest("POST", "/url", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	// make request to the handler
	mockHandler.POSTLongUrl(rr, req)

	if rr.Code != 201 {
		t.Errorf("Expected status code 200, got %d", rr.Code)
	}
}

// test whether post request process when given invalid json payload
func TestPOSTLongUrlBadRequest(t *testing.T) {
	mockHandler, _ := newMockHandler(t)

	body := []byte("not good json")

	// setup request and response recorder
	req := httptest.NewRequest("POST", "/url", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	// make request to the handler
	mockHandler.POSTLongUrl(rr, req)

	if rr.Code != 400 {
		t.Errorf("Expected status code 400, got %d", rr.Code)
	}
}

// test whether invalid url like "invalid-url" returns 400 bad request
func TestPOSTLongUrlInvalidUrl(t *testing.T) {
	mockHandler, _ := newMockHandler(t)

	// test data
	payload := struct {
		LongUrl string `json:"long_url"`
	}{
		LongUrl: "invalid-url",
	}
	body, _ := json.Marshal(payload)

	// setup request and response recorder
	req := httptest.NewRequest("POST", "/url", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	// make request to the handler
	mockHandler.POSTLongUrl(rr, req)

	if rr.Code != 400 {
		t.Errorf("Expected status code 400, got %d", rr.Code)
	}
}

/* = = = GET /s/{shortID} = = = */

func TestGETRedirectSuccess(t *testing.T) {
	mockHandler, mockRepo := newMockHandler(t)

	// test data
	testUrl := "https://example.com/test"
	shortId := "abc123"
	mockRepo.StoreUrl(testUrl, shortId)

	// mux is responsible for extracting the shortID from the URL and passing it to the handler function
	mux := http.NewServeMux()
	mux.HandleFunc("GET /s/{shortID}", mockHandler.RedirectToLongUrl)

	// setup request and response recorder
	req := httptest.NewRequest("GET", fmt.Sprintf("/s/%s", shortId), nil)
	rr := httptest.NewRecorder()

	mux.ServeHTTP(rr, req)

	if rr.Code != 302 {
		t.Errorf("Expected status code 302, got %d", rr.Code)
	}

	location := rr.Header().Get("Location")
	if location != testUrl {
		t.Errorf("Expected redirect location %s, got %s", testUrl, location)
	}
}

func TestGETRedirectUrlNotFound(t *testing.T) {
	mockHandler, _ := newMockHandler(t)

	// mux is responsible for extracting the shortID from the URL and passing it to the handler function
	mux := http.NewServeMux()
	mux.HandleFunc("GET /s/{shortID}", mockHandler.RedirectToLongUrl)

	// setup request and response recorder
	req := httptest.NewRequest("GET", "/s/nonexistent", nil)
	rr := httptest.NewRecorder()

	mux.ServeHTTP(rr, req)

	if rr.Code != 404 {
		t.Errorf("Expected status code 404, got %d", rr.Code)
	}
}

func TestGETRedirectInvalidShortID(t *testing.T) {
	mockHandler, _ := newMockHandler(t)

	// mux is responsible for extracting the shortID from the URL and passing it to the handler function
	mux := http.NewServeMux()
	mux.HandleFunc("GET /s/{shortID}", mockHandler.RedirectToLongUrl)

	// setup request and response recorder
	req := httptest.NewRequest("GET", "/s/invalid-short-id", nil)
	rr := httptest.NewRecorder()

	mux.ServeHTTP(rr, req)

	if rr.Code != 404 {
		t.Errorf("Expected status code 400, got %d", rr.Code)
	}
}
