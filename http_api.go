package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
)

// validationError is a display message for the API client. Storage errors
// are logged separately by storeError and never sent to the browser.
type validationError string

func (e validationError) Error() string { return string(e) }

func writeJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}

func apiError(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, map[string]string{"error": message})
}

// apiFieldError keeps legacy clients compatible and lets the UI select recovery by code.
func apiFieldError(w http.ResponseWriter, status int, message, code string) {
	writeJSON(w, status, map[string]string{"error": message, "code": code})
}

func storeError(w http.ResponseWriter, operation string, err error) {
	log.Printf("%s: %v", operation, err)
	apiError(w, http.StatusInternalServerError, "The local service could not complete the request.")
}

func readDemoJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	return readRequestJSON(w, r, target, 4096, "Send JSON request details.", "Invalid request body.")
}

// Decode exactly one bounded JSON value. Keep the existing message for each
// endpoint so the client can translate it in all three languages.
func readRequestJSON(w http.ResponseWriter, r *http.Request, target any, limit int64, wrongType, malformed string) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		apiError(w, http.StatusUnsupportedMediaType, wrongType)
		return false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	dec.DisallowUnknownFields()
	if dec.Decode(target) != nil || !errors.Is(dec.Decode(new(any)), io.EOF) {
		apiError(w, http.StatusBadRequest, malformed)
		return false
	}
	return true
}
