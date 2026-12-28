package json

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"greenlight/shared/types"
	"io"
	"net/http"
	"slices"
	"strings"
)

func WriteJSON(w http.ResponseWriter, status int, data any, headers http.Header) error {
	opts := []json.Options{
		json.Deterministic(true),
		jsontext.Multiline(true),
		json.WithMarshalers(types.RuntimeMarshaler),
	}

	js, err := json.Marshal(data, opts...)
	if err != nil {
		return err
	}

	js = append(js, '\n')

	for key, values := range headers {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(js)

	return nil
}

func ReadJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	opts := []json.Options{
		json.RejectUnknownMembers(true),
		json.WithUnmarshalers(types.RuntimeUnmarshaler),
	}

	err := json.UnmarshalRead(r.Body, dst, opts...)
	if err != nil {
		var synErr *jsontext.SyntacticError
		var semErr *json.SemanticError
		var maxBytesErr *http.MaxBytesError

		switch {
		case errors.As(err, &maxBytesErr):
			return convertMaxBytesErrorToBadRequest(maxBytesErr)

		case errors.As(err, &synErr):
			return convertSyntacticErrorToBadRequest(synErr)

		case errors.As(err, &semErr) && isClientSemanticError(semErr):
			return convertSemanticErrorToBadRequest(semErr)

		default:
			return err
		}
	}

	return nil
}

func isClientSemanticError(semErr *json.SemanticError) bool {
	if semErr.Err != nil {
		msgs := []string{
			"ambiguous object member name",
			"cannot derive concrete type for nil interface with finite type set",
			"Go struct has no exported fields",
			"value must be passed as a non-nil pointer reference",
		}
		if slices.Contains(msgs, semErr.Err.Error()) {
			return false
		}
	}

	if semErr.ByteOffset == 0 && semErr.JSONKind != jsontext.KindBeginObject {
		return true
	}

	if semErr.ByteOffset > 0 {
		return true
	}

	return false
}

func convertSemanticErrorToBadRequest(semErr *json.SemanticError) *types.Error {
	if errors.Is(semErr, json.ErrUnknownName) {
		return &types.Error{
			HttpErrorCode: http.StatusBadRequest,
			PublicError:   fmt.Sprintf("request body contains unknown key %s", semErr.JSONPointer),
			ErrorSlug:     strings.Join(strings.Split(strings.ToLower(http.StatusText(http.StatusBadRequest)), " "), "_"),
		}
	}

	var buf strings.Builder

	pointer := string(semErr.JSONPointer)
	if pointer == "" {
		pointer = "request body"
	}
	fmt.Fprintf(&buf, "%s contains an unsupported JSON type or invalid value", pointer)

	offset := semErr.ByteOffset
	if offset > 0 {
		fmt.Fprintf(&buf, " at position %d", offset)
	}

	return &types.Error{PublicError: buf.String(), HttpErrorCode: http.StatusBadRequest}
}

func convertSyntacticErrorToBadRequest(synErr *jsontext.SyntacticError) *types.Error {
	if errors.Is(synErr, io.ErrUnexpectedEOF) && synErr.ByteOffset == 0 {
		return &types.Error{PublicError: "request body must not be empty", HttpErrorCode: http.StatusBadRequest}
	}

	var buf strings.Builder

	pointer := string(synErr.JSONPointer)
	if pointer == "" {
		pointer = "request body"
	}
	fmt.Fprintf(&buf, "%s contains malformed JSON", pointer)

	offset := synErr.ByteOffset
	if offset > 0 {
		fmt.Fprintf(&buf, " at position %d", offset)
	}

	detail := synErr.Err.Error()

	if detail == "unexpected EOF" {
		detail = "unexpected end of JSON"
	}
	fmt.Fprintf(&buf, ": %s", detail)

	return &types.Error{PublicError: buf.String(), HttpErrorCode: http.StatusBadRequest}
}

func convertMaxBytesErrorToBadRequest(maxBytesErr *http.MaxBytesError) *types.Error {
	return &types.Error{
		PublicError:   fmt.Sprintf("request body must not be larger than %d bytes", maxBytesErr.Limit),
		HttpErrorCode: http.StatusBadRequest,
	}
}
