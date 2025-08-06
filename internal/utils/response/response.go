package response

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

type Response struct {
	Status string `json:"customStatus"`
	Error  string
}

const (
	StatusOk    = "OK"
	StatusError = "Error"
)

func WriteJsonError(resp http.ResponseWriter, status int, data interface{}) error {
	resp.Header().Set("Content-Type", "application/json")
	resp.WriteHeader(status)

	return json.NewEncoder(resp).Encode(data)
}

func GeneralError(err error) Response {
	return Response{
		Status: StatusError,
		Error:  err.Error(),
	}
}

func JsonValidationError(errors validator.ValidationErrors) Response {
	var errMsgs []string

	for _, err := range errors {
		switch err.ActualTag() {
		case "required":
			errMsgs = append(errMsgs, fmt.Sprintf("Missing mandatory field %s", err.Field()))
		default:
			errMsgs = append(errMsgs, fmt.Sprintf("%s is invalid", err.Field()))
		}
	}

	return Response{
		Status: StatusError,
		Error:  strings.Join(errMsgs, ", "),
	}
}
