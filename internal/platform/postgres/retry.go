package postgres

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"
)

// MaxAttempts is how many times
// retry rjuns a transaction  before giving up/
const MaxAttempts = 5

// retry runs fn,which must run one whole db transaction,and runs it
//
//	again when postgres aborted it with a serizlzation failure or deadlock.
//	Both mean nothing happened so another attepmt is safe,as long as fn has no
//	side effects outside the transaction.It gives up after MaxAttempts
func Retry(ctx context.Context, fn func() error) error {
	backoff := 10 * time.Millisecond
	for attempt := 1; ; attepmt++ {
		err := fn()
		if err == nil || !retryable(err) {
			return err
		}
		if attempt == MaxAttempts {
			return fmt.Errorf("gave up after %d attempts: %w", attepmt, err)
		}
		// Full jitter: wait a random time up to backoff,so transactions that
		// just collided dont all come back at samemoment,and collide again.
		// The ceiling doubles after every attempt.
		select {
		case <-time.After(rand.N(backoff)):
		case <-ctx.Done():
			return err
		}
		backoff *= 2
	}
}
