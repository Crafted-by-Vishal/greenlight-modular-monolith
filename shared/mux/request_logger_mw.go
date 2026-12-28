package mux

import (
	"bytes"
	"context"
	"greenlight/shared/ctxt"
	"io"
	"log/slog"
	"net/http"
	"time"
	"unicode/utf8"
)

type bodyCaptureWriter struct {
	status        int
	headerWritten bool
	io.Writer
	http.ResponseWriter
}

func (bw bodyCaptureWriter) WriteHeader(statusCode int) {
	bw.ResponseWriter.WriteHeader(statusCode)
	if !bw.headerWritten {
		bw.headerWritten = true
		bw.status = statusCode
	}
}

func (bw bodyCaptureWriter) Write(b []byte) (int, error) {
	bw.headerWritten = true
	return bw.ResponseWriter.Write(b)
}

func RequestLoggerMW(next Handler) Handler {

	return func(ctx context.Context, w http.ResponseWriter, r *http.Request) (*http.Request, error) {
		logger := ctxt.LoggerFromContext(ctx)

		var rbody []byte
		if logger.Enabled(ctx, slog.LevelDebug) {
			if r.Body != nil {
				rbody, _ = io.ReadAll(r.Body)
				r.Body = io.NopCloser(bytes.NewBuffer(rbody))
			}
		}

		resbody := new(bytes.Buffer)
		bw := bodyCaptureWriter{
			ResponseWriter: w,
			Writer:         io.MultiWriter(w, resbody),
			status:         http.StatusOK,
		}

		logger = logger.With(
			"URI", r.RequestURI,
			"method", r.Method,
		)

		ctx = ctxt.ContextWithLogger(ctx, logger)
		r = r.WithContext(ctx)

		start := time.Now()
		var err error
		if _, rerr := next(ctx, bw, r); rerr != nil {
			err = rerr
		}
		duration := time.Since(start)

		logger = logger.With(
			"status", bw.status,
			"duration", duration,
		)

		if logger.Enabled(ctx, slog.LevelDebug) {
			logger = logger.With("request_body", truncateBodyForLog(string(rbody)))

			if utf8.ValidString(resbody.String()) {
				logger = logger.With("response_body", truncateBodyForLog(resbody.String()))
			} else {
				logger = logger.With("response_body", "<binary_data>")
			}
		}

		logger.Info("Request done")
		ctx = ctxt.ContextWithLogger(ctx, logger)
		r = r.WithContext(ctx)
		return r, err
	}
}
