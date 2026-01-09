package shelf

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
)

// func WriteJSON(w http.ResponseWriter, status int, payload any, headers http.Header) error {
// 	data, err := json.Marshal(payload)
// 	if err != nil {
// 		return err
// 	}

// 	maps.Copy(w.Header(), headers)

// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(status)

// 	_, err = w.Write(data)
// 	if err != nil {
// 		return err
// 	}

// 	return nil
// }

// WriteJSON writes a JSON response to the http.ResponseWriter.
// It returns an error if the payload cannot be encoded to JSON.
func WriteJSON(w http.ResponseWriter, status int, payload any, headers http.Header) error {
	maps.Copy(w.Header(), headers)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	encoder := json.NewEncoder(w)
	err := encoder.Encode(payload)
	if err != nil {
		return err
	}

	return nil
}

// ReadJSON reads and decodes a JSON request body into the provided destination struct.
func ReadJSON(r *http.Request, dest any) error {
	if r.Header.Get("Content-Type") != "application/json" {
		return errors.New("invalid Content-Type; Expected application/json")
	}

	decoder := json.NewDecoder(r.Body)

	decoder.DisallowUnknownFields()

	err := decoder.Decode(dest)
	if err != nil {
		var syntaxError *json.SyntaxError
		var unmarshalTypeError *json.UnmarshalTypeError
		var invalidUnmarshalError *json.InvalidUnmarshalError

		switch {
		case errors.As(err, &syntaxError):
			return fmt.Errorf("request body contains badly-formed JSON (at position %d)", syntaxError.Offset)
		case errors.Is(err, io.EOF):
			return errors.New("request body must not be empty")
		case errors.As(err, &unmarshalTypeError):
			if unmarshalTypeError.Field != "" {
				return fmt.Errorf("request body contains an invalid value for the %q field (at position %d)", unmarshalTypeError.Field, unmarshalTypeError.Offset)
			}
			return fmt.Errorf("request body contains an invalid JSON type (at position %d)", unmarshalTypeError.Offset)
		case errors.As(err, &invalidUnmarshalError):
			panic(err)
		// case err.Error() == "http: request body too large":
		// 	return fmt.Errorf("request body must not be larger than %d bytes", maxBytes)
		case errors.Is(err, io.ErrUnexpectedEOF):
			return errors.New("request body contains badly-formed JSON")
		default:
			return err
		}
	}

	err = decoder.Decode(&struct{}{})
	if err != io.EOF {
		return errors.New("request body must only contain a single JSON value")
	}

	return nil
}
