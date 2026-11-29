package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type H map[string]any

func WriteJSON(w http.ResponseWriter, statusCode int, data any) {
	if statusCode == http.StatusNoContent {
		w.WriteHeader(statusCode)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Println("error during writing json:", err)
	}
}

func WriteError(w http.ResponseWriter, status int, text string) {
	WriteJSON(w, status, H{"error": text})
}

func CheckStatus(resp *http.Response, expected int) error {
	if resp.StatusCode == expected {
		return nil
	}

	body, _ := io.ReadAll(resp.Body)
	return fmt.Errorf("HTTP status %d, expected %d: %s", resp.StatusCode, expected, body)
}
