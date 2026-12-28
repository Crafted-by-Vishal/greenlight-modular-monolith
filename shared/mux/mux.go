package mux

import (
	"context"
	"greenlight/shared/ctxt"
	"net/http"
)

type Handler func(ctx context.Context, w http.ResponseWriter, r *http.Request) (*http.Request, error)

type Mux struct {
	*http.ServeMux
	mws []Middleware
}

func New() *Mux {
	mux := &Mux{ServeMux: http.NewServeMux()}

	return mux
}

func (mux *Mux) AddRootMWs(mws ...Middleware) {
	mux.mws = mws
}

func (mux *Mux) Handle(pattern string, handler http.Handler) {
	mux.ServeMux.Handle(pattern, handler)
}

func (mux *Mux) HandleRoute(pattern string, handler Handler, mws ...Middleware) {
	chain := ChainMiddleware(handler, mws...)
	chain = ChainMiddleware(chain, mux.mws...)

	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		correlationId := GetCorrelationId(ctx, r)
		logger := ctxt.LoggerFromContext(ctx).With("Correlation-ID", correlationId)
		ctx = ctxt.ContextWithCorrelation(ctx, correlationId)

		ctx = ctxt.ContextWithLogger(ctx, logger)
		r = r.WithContext(ctx)

		if r, err := chain(ctx, w, r); err != nil {
			ResponseErrorHandlerFunc(w, r, err)
			return
		}

	})

	mux.Handle(pattern, h)
}
