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
