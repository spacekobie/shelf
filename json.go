package main

import (
	"encoding/json"
	"maps"
	"net/http"
)

func WriteJSON(w http.ResponseWriter, status int, payload any, headers http.Header) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	maps.Copy(w.Header(), headers)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_, err = w.Write(data)
	if err != nil {
		return err
	}

	return nil
}

func ReadJSON() {

}

