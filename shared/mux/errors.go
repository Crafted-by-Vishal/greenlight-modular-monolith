package mux

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"greenlight/shared/ctxt"
	"greenlight/shared/types"
	"net/http"
	"strings"
)

func ResponseErrorHandlerFunc(w http.ResponseWriter, r *http.Request, err error) {
	response, statusCode := httpErrorResponseFromErr(err)

	ctxt.LoggerFromContext(r.Context()).With("error", err).Error("Handling HTTP error")

	if err := writeJSON(w, statusCode, response, nil); err != nil {
		ctxt.LoggerFromContext(r.Context()).With("error", err).Error("Failed to send error response")
	}
}

func writeJSON(w http.ResponseWriter, status int, data any, headers http.Header) error {

	opts := []json.Options{
		json.Deterministic(true),
		jsontext.Multiline(true),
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

type HttpErrorResponse struct {
	Message string            `json:"message"`
	Slug    string            `json:"slug"`
	Details []HttpErrorDetail `json:"details,omitempty"`
}

type HttpErrorDetail struct {
	EntityType string `json:"entity_type,omitempty"`
	EntityID   string `json:"entity_id,omitempty"`
	ErrorSlug  string `json:"error_slug,omitempty"`
	Message    string `json:"message,omitempty"`
}

func httpErrorResponseFromErr(err error) (HttpErrorResponse, int) {
	publicError := "Internal Server Error"
	statusCode := http.StatusInternalServerError

	errorSlug := strings.ToLower(strings.ReplaceAll(publicError, " ", "_"))

	var commonErr *types.Error
	if errors.As(err, &commonErr) {
		if commonErr.PublicError != "" {
			publicError = commonErr.PublicError
		}
		if commonErr.ErrorSlug != "" {
			errorSlug = commonErr.ErrorSlug
		}
		if commonErr.HttpErrorCode != 0 {
			statusCode = commonErr.HttpErrorCode
		}
	}
	if commonErr == nil {
		commonErr = &types.Error{}
	}

	httpDetails := make([]HttpErrorDetail, 0, len(commonErr.Details))
	for _, detail := range commonErr.Details {
		httpDetails = append(httpDetails, HttpErrorDetail(detail))
	}

	httpErrorResponse := HttpErrorResponse{
		Slug:    errorSlug,
		Message: publicError,
		Details: httpDetails,
	}

	return httpErrorResponse, statusCode
}
