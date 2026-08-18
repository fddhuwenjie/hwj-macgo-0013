package application

import (
	"context"
	"time"
)

func (s *Service) RetryOperation(ctx context.Context, op func() error, timeout time.Duration) error {
	return s.sched.RetryWithTimeout(context.Background(), op, timeout)
}
