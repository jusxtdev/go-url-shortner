package controller

import (
	"net/http"

	"github.com/jusxtdev/go-url-shortner/internal/response"
)

type URLController struct {}

func NewURLController() *URLController {
	return &URLController{}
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

	// check if long url exists
		// respond with existing short url

	// generate new identifier

	// store long_url and it's shortened url

	// respond with short url 
	resp := response.Response{
		Status: true, 
		Msg: "short url created", 
		Data: map[string]string{
			"short_url" : "shorted",
		},
	}
	response.WriteJSONResponse(w, http.StatusCreated, resp)
}
