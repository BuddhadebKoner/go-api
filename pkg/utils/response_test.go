package utils

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteErrorResponse(t *testing.T) {
	recorder := httptest.NewRecorder()

	if err := WriteErrorResponse(recorder, http.StatusNotFound, "user not found"); err != nil {
		t.Fatalf("WriteErrorResponse() error = %v", err)
	}

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status code = %d, want %d", recorder.Code, http.StatusNotFound)
	}

	var response struct {
		Status string `json:"status"`
		Msg    string `json:"msg"`
		Data   []any  `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if response.Status != "error" || response.Msg != "user not found" || len(response.Data) != 0 {
		t.Fatalf("unexpected response: %#v", response)
	}
}

func TestWriteResponse(t *testing.T) {
	recorder := httptest.NewRecorder()

	if err := WriteResponse(recorder, http.StatusCreated, "success", "user created", []string{"user"}); err != nil {
		t.Fatalf("WriteResponse() error = %v", err)
	}

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status code = %d, want %d", recorder.Code, http.StatusCreated)
	}

	var response struct {
		Status string   `json:"status"`
		Msg    string   `json:"msg"`
		Data   []string `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if response.Status != "success" || response.Msg != "user created" || len(response.Data) != 1 || response.Data[0] != "user" {
		t.Fatalf("unexpected response: %#v", response)
	}
}
