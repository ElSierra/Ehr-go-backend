package util

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Response map[string]interface{}

type SuccessResponse struct {
	Data    any    `json:"data"`
	Message string `json:"message"`
	Status  int    `json:"status"`
}
type ErrorResponse struct {
	Error   string `json:"error"`
	Status  int    `json:"status"`
}

func SendSuccessResponse(w http.ResponseWriter, message string, data any, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	successResponse := SuccessResponse{
		Data:    data,
		Message: message,
		Status:  status,
	}

	marshalledResponse, err := json.MarshalIndent(successResponse, "", " ")

	if err != nil {
		fmt.Println("error in response", err.Error())
	}
	w.Write(marshalledResponse)

}

func SendErrorMessage(w http.ResponseWriter, status int, error string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	successResponse := ErrorResponse{
	
		Status:  status,
		Error:   error,
	}

	marshalledResponse, err := json.MarshalIndent(successResponse, "", " ")

	if err != nil {
		fmt.Println("error in response", err.Error())
	}
	w.Write(marshalledResponse)

}
