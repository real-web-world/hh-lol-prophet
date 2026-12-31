package bdk

import (
	"context"
	"errors"
	"time"
)

// Retry 同步重试 fn，最多 attempts 次，每次失败后等待 delay。
func Retry(fn func() error, delay time.Duration, attempts int) error {
	if attempts <= 0 {
		return errors.New("attempts must be greater than 0")
	}
	var lastErr error
	for i := 0; i < attempts; i++ {
		lastErr = fn()
		if lastErr == nil {
			return nil
		}
		if i == attempts-1 {
			break
		}
		time.Sleep(delay)
	}
	return lastErr
}

// RetryCtx 支持取消的重试。
func RetryCtx(ctx context.Context, fn func() error, delay time.Duration, attempts int) error {
	if attempts <= 0 {
		return errors.New("attempts must be greater than 0")
	}
	var lastErr error
	for i := 0; i < attempts; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		lastErr = fn()
		if lastErr == nil {
			return nil
		}
		if i == attempts-1 {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}
	return lastErr
}
