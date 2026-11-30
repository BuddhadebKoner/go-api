package utils

import (
	"encoding/json"
	"net/http"
)

type APIResponse struct {
	Status string `json:"status"`
	Msg    string `json:"msg"`
	Data   any    `json:"data"`
}

func WriteResponse(w http.ResponseWriter, statusCode int, status, msg string, data any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	return json.NewEncoder(w).Encode(APIResponse{
		Status: status,
		Msg:    msg,
		Data:   data,
	})
}

func WriteErrorResponse(w http.ResponseWriter, statusCode int, msg string) error {
	return WriteResponse(w, statusCode, "error", msg, []any{})
}
