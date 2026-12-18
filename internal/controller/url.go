package controller

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/jusxtdev/go-url-shortner/config"
	"github.com/jusxtdev/go-url-shortner/internal/repository"
	"github.com/jusxtdev/go-url-shortner/internal/response"
	"github.com/jusxtdev/go-url-shortner/internal/shortid"
)

type URLController struct {
	UrlRepo *repository.UrlRepository
	Config *config.Env
}

func NewURLController(db *sql.DB, config *config.Env) *URLController {
	repo := &repository.UrlRepository{Db: db}
	return &URLController{
		UrlRepo: repo,
		Config: config,
	}
}

func (c *URLController) Health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteMethodNotAllowed(w)
		return
	}
	response.WriteJSONResponse(w, http.StatusOK, response.Response{Status: true, Msg: "alive"})
}

type POSTLongUrlRequest struct {
	Long_url string `json:"long_url"` 
}
func (c *URLController) POSTLongUrl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.WriteMethodNotAllowed(w)
		return
	}
	// decode body
	var payload POSTLongUrlRequest
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil{
		response.WriteJSONResponse(w, http.StatusBadRequest, response.Response{
			Status: false,
			Msg: "bad request",
		})
	}

	// check if long url exists
	exists, err := c.UrlRepo.ExistsLongUrl(r.Context(), payload.Long_url)
	if err != nil {
		fmt.Printf("error : %v", err)
		response.WriteJSONResponse(w, http.StatusInternalServerError, response.Response{Status: false,Msg: "internal server error"})
	}
	if exists {
		// respond with existing short url
		identifier, err := c.UrlRepo.SelectIdentifierFromLongUrl(r.Context(), payload.Long_url)
		if err != nil {
			fmt.Printf("error : %v", err)
			response.WriteJSONResponse(w, http.StatusInternalServerError, response.Response{Status: false,Msg: "internal server error"})
			return
		}

		shortUrl := shortid.GetUrlFromShortID(c.Config.BASE_URL, identifier)
		resp := response.Response{
			Status: true,
			Msg: "short url already exists",
			Data: map[string]string{
				"short_url" : shortUrl,
			},
		}
		response.WriteJSONResponse(w, http.StatusOK, resp)
		return
		}

	// generate new identifier
	identifier, err := shortid.GenerateShortID(8)
	if err != nil {
		fmt.Printf("error : %v", err)
		response.WriteJSONResponse(w, http.StatusInternalServerError, response.Response{Status: false,Msg: "internal server error"})
		return
	}

	// store long_url and it's identifier
	err = c.UrlRepo.InsertUrl(r.Context(), payload.Long_url, identifier)
	if err != nil {
		fmt.Printf("error : %v", err)
		response.WriteJSONResponse(w, http.StatusInternalServerError, response.Response{Status: false,Msg: "internal server error"})
		return
	}

	shortUrl := shortid.GetUrlFromShortID(c.Config.BASE_URL, identifier)

	// respond with short url 
	resp := response.Response{
		Status: true, 
		Msg: "short url created", 
		Data: map[string]string{
			"short_url" : shortUrl,
		},
	}
	response.WriteJSONResponse(w, http.StatusCreated, resp)
}

func (c *URLController) RedirectToLongUrl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteMethodNotAllowed(w)
		return
	}
	identifier := r.PathValue("shortID")
	if identifier == "" {
		response.WriteJSONResponse(w, http.StatusNotFound, response.Response{Status: false, Msg: "not found"})
		return
	}

	longUrl, err := c.UrlRepo.SelectLongUrlFromIdentifier(r.Context(), identifier)
	if err != nil {
		fmt.Printf("error : %v", err)
		response.WriteJSONResponse(w, http.StatusInternalServerError, response.Response{Status: false, Msg: "internal server error"})
		return
	}
	if longUrl == "" {
		response.WriteJSONResponse(w, http.StatusNotFound, response.Response{Status: false, Msg: "not found"})
		return
	}

	http.Redirect(w, r, longUrl, http.StatusFound)
}
