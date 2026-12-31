package review

import (
	"encoding/json"
	"errors"
	"io"
)

func decodeCreateRequest(body io.Reader) (CreateRequest, error) {
	var request CreateRequest
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&request)
	if err != nil {
		return request, err
	}
	var trailing any
	err = decoder.Decode(&trailing)
	if err == nil {
		return request, errors.New("only one JSON value is allowed")
	}
	if !errors.Is(err, io.EOF) {
		return request, err
	}
	return request, nil
}
