package mux

import (
	"context"
	"fmt"
	"net/http"
)

func RecoverMW(next Handler) Handler {
	return func(ctx context.Context, w http.ResponseWriter, r *http.Request) (*http.Request, error) {
		defer func() {
			pv := recover()
			if pv != nil {
				w.Header().Set("Connection", "close")
				fmt.Println("[RecoverMW] recovered from panic:", pv)
			}
		}()

		return next(ctx, w, r)
	}
}
