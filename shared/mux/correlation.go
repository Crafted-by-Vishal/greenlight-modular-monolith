package mux

import (
	"context"
	"greenlight/shared/ctxt"
	"net/http"
)

func GetCorrelationId(ctx context.Context, r *http.Request) string {
	var correlationId string
	if cid := r.Header.Get("Correlation-ID"); cid != "" {
		correlationId = cid
	} else {
		correlationId = ctxt.CorrelationIDFromContext(ctx)
	}
	return correlationId
}
