package mux

import (
	"slices"
)

type Middleware func(Handler) Handler

func ChainMiddleware(root Handler, mws ...Middleware) Handler {

	chain := root

	for _, mw := range slices.Backward(mws) {
		chain = mw(chain)
	}

	return chain
}
