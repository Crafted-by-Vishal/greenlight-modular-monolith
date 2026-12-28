package main

import (
	"context"
	"database/sql"
	"flag"
	"greenlight/config"
	"greenlight/shared/log"
	"greenlight/svc"
	"greenlight/vcs"
	"log/slog"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

var version = vcs.Version()

func main() {
	cfg := config.Config{Version: version}
	flag.IntVar(&cfg.Port, "port", 4000, "Server port")
	flag.StringVar(&cfg.Env, "env", "development", "Environment (development|staging|production)")

	dsn := os.Getenv("GREENLIGHT_DB_DSN")
	if dsn == "" {
		panic("GREENLIGHT_DB_DSN env variable not set")
	}
	cfg.DB.Dsn = dsn

	flag.IntVar(&cfg.DB.MaxOpenConns, "db-max-open-conns", 25, "PostgreSQL max open connections")
	flag.IntVar(&cfg.DB.MaxIdleConns, "db-max-idle-conns", 25, "PostgreSQL max idle connections")
	flag.DurationVar(&cfg.DB.MaxIdleTime, "db-max-idle-time", 15*time.Minute, "PostgreSQL max connection idle time")

	flag.BoolVar(&cfg.Limiter.Enabled, "limiter-enabled", true, "Enable rate limiter")
	flag.Float64Var(&cfg.Limiter.Rps, "limiter-rps", 2, "Rate limiter maximum requests per second")
	flag.IntVar(&cfg.Limiter.Burst, "limiter-burst", 4, "Rate limiter maximum burst")

	flag.StringVar(&cfg.Smtp.Host, "smtp-host", "sandbox.smtp.mailtrap.io", "SMTP host")
	flag.IntVar(&cfg.Smtp.Port, "smtp-port", 2525, "SMTP port")

	smtpUsername := os.Getenv("SMTP_USERNAME")
	if smtpUsername == "" {
		panic("SMTP_USERNAME env variable not set")
	}
	cfg.Smtp.Username = smtpUsername
	smtpPassword := os.Getenv("SMTP_PASSWORD")
	if smtpPassword == "" {
		panic("SMTP_PASSWORD env variable not set")
	}
	cfg.Smtp.Password = smtpPassword

	flag.StringVar(&cfg.Smtp.Sender, "smtp-sender", "Greenlight <no-reply@greenlight.alexedwards.net>", "SMTP sender")

	flag.Func("cors-trusted-origins", "Trusted CORS origins (space separated)", func(val string) error {
		cfg.Cors.TrustedOrigins = strings.Fields(val)
		return nil
	})

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		panic("JWT_SECRET env variable not set")
	}
	cfg.Jwt.Secret = jwtSecret

	flag.Parse()
	log.Init(slog.LevelInfo, version, cfg.Env)

	ctx := context.Background()

	db, err := openDB(cfg)
	if err != nil {
		panic(err)
	}

	svc, err := svc.New(ctx, db, cfg)
	if err != nil {
		panic(err)
	}

	err = svc.Run()
	if err != nil {
		panic(err)
	}

}

func openDB(cfg config.Config) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.DB.Dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(cfg.DB.MaxOpenConns)

	db.SetMaxIdleConns(cfg.DB.MaxIdleConns)

	db.SetConnMaxIdleTime(cfg.DB.MaxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
