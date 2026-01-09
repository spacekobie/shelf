package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

type mockPayload struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
}

func TestWriteJSON(t *testing.T) {
	tests := []struct {
		name           string
		status         int
		payload        any
		headers        http.Header
		expectedStatus int
		expectedBody   string
		expectedHeader string
		wantErr        bool
	}{
		{
			name:   "successful write",
			status: http.StatusOK,
			payload: mockPayload{
				Message: "success",
				Status:  200,
			},
			headers:        http.Header{"X-Custom-Header": []string{"custom-value"}},
			expectedStatus: http.StatusOK,
			expectedBody:   `{"message":"success","status":200}`,
			expectedHeader: "custom-value",
			wantErr:        false,
		},
		{
			name:   "error status",
			status: http.StatusBadRequest,
			payload: map[string]string{
				"error": "bad request",
			},
			headers:        nil,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"error":"bad request"}`,
			wantErr:        false,
		},
		{
			name:           "encoding error",
			status:         http.StatusOK,
			payload:        make(chan int), // Channels cannot be marshaled to JSON
			headers:        nil,
			expectedStatus: http.StatusOK,
			wantErr:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			err := WriteJSON(w, tt.status, tt.payload, tt.headers)

			if (err != nil) != tt.wantErr {
				t.Errorf("WriteJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if w.Code != tt.expectedStatus {
					t.Errorf("WriteJSON() status = %v, want %v", w.Code, tt.expectedStatus)
				}

				if w.Header().Get("Content-Type") != "application/json" {
					t.Errorf("WriteJSON() Content-Type = %v, want application/json", w.Header().Get("Content-Type"))
				}

				if tt.headers != nil {
					if val := w.Header().Get("X-Custom-Header"); val != tt.expectedHeader {
						t.Errorf("WriteJSON() X-Custom-Header = %v, want %v", val, tt.expectedHeader)
					}
				}

				// Trim newline because Encode adds one
				gotBody := strings.TrimSpace(w.Body.String())
				if gotBody != tt.expectedBody {
					t.Errorf("WriteJSON() body = %v, want %v", gotBody, tt.expectedBody)
				}
			}
		})
	}
}

func TestReadJSON(t *testing.T) {
	type data struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	tests := []struct {
		name        string
		contentType string
		body        string
		dest        any
		wantErr     bool
		errContains string
	}{
		{
			name:        "successful read",
			contentType: "application/json",
			body:        `{"name":"John","age":30}`,
			dest:        &data{},
			wantErr:     false,
		},
		{
			name:        "invalid content type",
			contentType: "text/plain",
			body:        `{"name":"John","age":30}`,
			dest:        &data{},
			wantErr:     true,
			errContains: "invalid Content-Type",
		},
		{
			name:        "malformed JSON",
			contentType: "application/json",
			body:        `{"name":"John", "age":}`,
			dest:        &data{},
			wantErr:     true,
			errContains: "badly-formed JSON",
		},
		{
			name:        "empty body",
			contentType: "application/json",
			body:        ``,
			dest:        &data{},
			wantErr:     true,
			errContains: "must not be empty",
		},
		{
			name:        "unmarshal type error",
			contentType: "application/json",
			body:        `{"name":"John","age":"thirty"}`,
			dest:        &data{},
			wantErr:     true,
			errContains: "invalid value for the \"age\" field",
		},
		{
			name:        "unknown field",
			contentType: "application/json",
			body:        `{"name":"John","age":30,"extra":"field"}`,
			dest:        &data{},
			wantErr:     true,
			errContains: "unknown field \"extra\"",
		},
		{
			name:        "multiple JSON values",
			contentType: "application/json",
			body:        `{"name":"John"}{"name":"Jane"}`,
			dest:        &data{},
			wantErr:     true,
			errContains: "must only contain a single JSON value",
		},
		{
			name:        "incomplete JSON",
			contentType: "application/json",
			body:        `{"name":"John"`,
			dest:        &data{},
			wantErr:     true,
			errContains: "badly-formed JSON",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/", bytes.NewBufferString(tt.body))
			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}

			err := ReadJSON(req, tt.dest)

			if (err != nil) != tt.wantErr {
				t.Errorf("ReadJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errContains != "" {
				if !strings.Contains(err.Error(), tt.errContains) {
					t.Errorf("ReadJSON() error = %v, should contain %v", err, tt.errContains)
				}
			}

			if !tt.wantErr {
				expected := &data{Name: "John", Age: 30}
				if !reflect.DeepEqual(tt.dest, expected) {
					t.Errorf("ReadJSON() dest = %+v, want %+v", tt.dest, expected)
				}
			}
		})
	}
}

func TestReadJSON_Panic(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("ReadJSON did not panic on non-pointer dest")
		}
	}()

	req := httptest.NewRequest("POST", "/", bytes.NewBufferString(`{"name":"John"}`))
	req.Header.Set("Content-Type", "application/json")
	
	var dest struct {
		Name string `json:"name"`
	}
	
	_ = ReadJSON(req, dest)
}
