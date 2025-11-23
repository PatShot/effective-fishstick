// Package packingjson is just a wrapper around json header additions and packing our APIs.
package packingjson

import (
	"encoding/json"
	"net/http"
)

func PackJson(data any, w http.ResponseWriter, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func ReadBodyJson(r *http.Request, data any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	return decoder.Decode(data)
}
