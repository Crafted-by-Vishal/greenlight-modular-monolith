package transaction

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	backoff "github.com/cenkalti/backoff/v5"
)

const couldNotSerializeAccessErrMsg = "could not serialize access"

type Transaction interface {
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)
}

func UpdateInTx(
	ctx context.Context,
	txn Transaction,
	fn func(ctx context.Context, tx *sql.Tx) error,
) error {
	b := backoff.NewExponentialBackOff()
	b.InitialInterval = time.Millisecond
	b.MaxInterval = 500 * time.Millisecond
	b.Multiplier = 2.0
	b.RandomizationFactor = 0.5

	_, err := backoff.Retry(
		ctx,
		func() (struct{}, error) {
			err := updateInTx(ctx, txn, fn)
			if err != nil {
				if strings.Contains(err.Error(), couldNotSerializeAccessErrMsg) {
					// Retryable
					return struct{}{}, err
				} else {
					return struct{}{}, backoff.Permanent(err)
				}
			}

			return struct{}{}, nil
		},
		backoff.WithBackOff(b),
		backoff.WithMaxTries(10),
	)

	return err
}

func updateInTx(
	ctx context.Context,
	txn Transaction,
	fn func(ctx context.Context, tx *sql.Tx) error,
) (err error) {
	tx, err := txn.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return fmt.Errorf("could not begin transaction (possible pool exhaustion — context deadline exceeded): %w", err)
		}
		return fmt.Errorf("could not begin transaction: %w", err)
	}

	defer func() {
		if err != nil {
			if rberr := tx.Rollback(); rberr != nil {
				err = errors.Join(err, rberr)
			}
			return
		}
		err = tx.Commit()
	}()

	return fn(ctx, tx)
}
