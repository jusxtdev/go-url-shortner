package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/jusxtdev/go-url-shortner/internal/apperrors"
	"github.com/jusxtdev/go-url-shortner/internal/response"
	"github.com/jusxtdev/go-url-shortner/internal/service"
)

type URLHandler struct {
	UrlService *service.UrlService
	Logger     *slog.Logger
}

func NewURLHandler(urlService *service.UrlService, logger *slog.Logger) *URLHandler {
	return &URLHandler{
		UrlService: urlService,
		Logger:     logger,
	}
}

func (h *URLHandler) Health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteMethodNotAllowed(w)
		return
	}
	response.WriteJSONResponse(w, http.StatusOK, response.Response{Status: true, Msg: "alive"})
}

type POSTLongUrlRequest struct {
	Long_url string `json:"long_url"`
}

func (h *URLHandler) POSTLongUrl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.WriteMethodNotAllowed(w)
		return
	}
	// decode body
	var payload POSTLongUrlRequest
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		h.Logger.Warn("invalid request payload", "operation", "create_short_url", "error", err)
		response.WriteJSONResponse(w, http.StatusBadRequest, response.Response{
			Status: false,
			Msg:    "bad request",
		})
		return
	}

	isValid := h.UrlService.IsValidUrl(payload.Long_url)
	if !isValid {
		h.Logger.Warn("invalid long url rejected", "operation", "create_short_url")
		response.WriteJSONResponse(w, http.StatusBadRequest, response.Response{
			Status: false,
			Msg:    "invalid url",
		})
		return
	}

	shortUrl, err := h.UrlService.AddUrl(r.Context(), payload.Long_url)
	if err != nil {
		// AddUrl logs the underlying failure; avoid logging the same error twice.
		response.WriteJSONResponse(w, http.StatusInternalServerError, response.Response{Status: false, Msg: "internal server error"})
		return
	}

	// respond with short url
	resp := response.Response{
		Status: true,
		Msg:    "short url created",
		Data: map[string]string{
			"short_url": shortUrl,
		},
	}
	response.WriteJSONResponse(w, http.StatusCreated, resp)
}

func (h *URLHandler) RedirectToLongUrl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteMethodNotAllowed(w)
		return
	}
	identifier := r.PathValue("shortID")
	if identifier == "" {
		h.Logger.Warn("missing short id", "operation", "redirect")
		response.WriteJSONResponse(w, http.StatusNotFound, response.Response{Status: false, Msg: "not found"})
		return
	}
	longUrl, err := h.UrlService.GetLongUrl(r.Context(), identifier)
	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrUrlNotFound):
			response.WriteJSONResponse(w, http.StatusNotFound, response.Response{Status: false, Msg: "not found"})
			return
		default:
			// GetLongUrl logs the underlying failure; avoid logging the same error twice.
			response.WriteJSONResponse(w, http.StatusInternalServerError, response.Response{Status: false, Msg: "internal server error"})
			return
		}
	}

	http.Redirect(w, r, longUrl, http.StatusFound)
}
