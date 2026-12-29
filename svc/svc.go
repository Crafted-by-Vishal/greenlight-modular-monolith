package svc

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"greenlight/config"
	"greenlight/modules"
	"greenlight/modules/auth/api/authmw"
	"greenlight/modules/contracts"
	"greenlight/modules/mailer"
	"greenlight/modules/movies"
	"greenlight/modules/tokens"
	"greenlight/modules/users"
	"greenlight/shared/background"
	"greenlight/shared/json"
	"greenlight/shared/mux"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

type Svc struct {
	cfg        config.Config
	mux        *mux.Mux
	background *background.Background
}

func New(ctx context.Context, db *sql.DB, cfg config.Config) (Svc, error) {
	router := mux.New()
	contracts := &contracts.Contracts{}

	authmw := authmw.NewAuthMW(contracts)

	router.AddRootMWs(
		mux.RecoverMW,
		mux.RequestLoggerMW,
		authmw.AuthenticateMW,
	)

	background := &background.Background{WaitGroup: &sync.WaitGroup{}}
	modules := []modules.Module{
		users.NewModule(background, db, contracts),
		tokens.NewModule(background, cfg, db, contracts),
		mailer.NewModule(background, cfg, contracts),
		movies.NewModule(background, db, contracts, authmw),
	}

	for _, m := range modules {
		err := m.Init(ctx)
		if err != nil {
			return Svc{}, fmt.Errorf("error initializing module %s: %w", m.Name(), err)
		}

		err = m.Register(ctx, contracts)
		if err != nil {
			return Svc{}, fmt.Errorf("error registering module %s: %w", m.Name(), err)
		}
	}

	if err := contracts.Verify(); err != nil {
		return Svc{}, fmt.Errorf("contracts verification failed: %w", err)
	}

	for _, m := range modules {
		err := m.RegisterRoutes(ctx, router)
		if err != nil {
			return Svc{}, fmt.Errorf("error registering routes for module %s: %w", m.Name(), err)
		}
	}

	return Svc{
		mux:        router,
		cfg:        cfg,
		background: background,
	}, nil
}

func (svc *Svc) Run() error {

	svc.mux.HandleRoute(
		"GET /v1/healthcheck",
		func(ctx context.Context, w http.ResponseWriter, r *http.Request) (*http.Request, error) {
			data := map[string]any{
				"status": "available",
				"system_info": map[string]string{
					"environment": svc.cfg.Env,
					"version":     svc.cfg.Version,
				},
			}

			err := json.WriteJSON(w, http.StatusOK, data, nil)
			if err != nil {
				return r, err
			}
			return r, nil
		},
	)

	svr := http.Server{
		Addr:              fmt.Sprintf(":%d", svc.cfg.Port),
		Handler:           svc.mux,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      15 * time.Second,
	}

	shutdownErr := make(chan error)

	go func() {
		shutdownChan := make(chan os.Signal, 1)
		signal.Notify(shutdownChan, syscall.SIGINT, syscall.SIGTERM)
		sig := <-shutdownChan

		fmt.Printf("stopping server on receiving signal: %v\n", sig)

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		shutdownErr <- svr.Shutdown(ctx)
	}()

	fmt.Println("starting service")

	err := svr.ListenAndServe()
	if !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("service failed: %w", err)
	}

	err = <-shutdownErr
	if err != nil {
		return fmt.Errorf("failed to gracefully shutdown server: %v\n", err)
	}

	fmt.Println("waiting for background tasks...")

	svc.background.Wait()

	fmt.Println("gracefull service shutdown complete...")

	return nil
}
