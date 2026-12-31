package bdk

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync"
	"time"
)

// Retrier 重试策略。Go 1.27 泛型方法允许在类型作用域内返回任意结果类型，
// 调用方无需再捕获外层变量；Jitter 为 true 时对等待时长加入随机抖动，缓解限流惊群。
type Retrier struct {
	Delay    time.Duration
	Attempts int
	Jitter   bool

	mu  sync.Mutex
	rng *rand.Rand
}

// Do 同步重试 fn，最多 Attempts 次，返回首次成功的结果。
func (r *Retrier) Do[T any](fn func() (T, error)) (T, error) {
	var zero T
	if r.Attempts <= 0 {
		return zero, errors.New("attempts must be greater than 0")
	}
	var lastErr error
	for i := range r.Attempts {
		v, err := fn()
		if err == nil {
			return v, nil
		}
		lastErr = err
		if i == r.Attempts-1 {
			break
		}
		time.Sleep(r.wait(i))
	}
	return zero, lastErr
}

// DoCtx 支持取消的重试，返回首次成功的结果。
func (r *Retrier) DoCtx[T any](ctx context.Context, fn func() (T, error)) (T, error) {
	var zero T
	if r.Attempts <= 0 {
		return zero, errors.New("attempts must be greater than 0")
	}
	var lastErr error
	for i := range r.Attempts {
		if err := ctx.Err(); err != nil {
			return zero, err
		}
		v, err := fn()
		if err == nil {
			return v, nil
		}
		lastErr = err
		if i == r.Attempts-1 {
			break
		}
		timer := time.NewTimer(r.wait(i))
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return zero, ctx.Err()
		case <-timer.C:
		}
	}
	return zero, lastErr
}

// wait 计算第 i 次失败后的等待时长；启用 Jitter 时用 (*rand.Rand).N 泛型方法生成 [0, delay/2) 抖动。
func (r *Retrier) wait(i int) time.Duration {
	d := r.Delay
	if !r.Jitter || d <= 0 {
		return d
	}
	r.mu.Lock()
	if r.rng == nil {
		r.rng = rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), uint64(i+1)))
	}
	jitter := time.Duration(r.rng.N(int64(d/2 + 1)))
	r.mu.Unlock()
	return d + jitter
}

// Retry 同步重试 fn，最多 attempts 次，每次失败后等待 delay。
func Retry(fn func() error, delay time.Duration, attempts int) error {
	_, err := (&Retrier{Delay: delay, Attempts: attempts}).Do(func() (struct{}, error) {
		return struct{}{}, fn()
	})
	return err
}

// RetryCtx 支持取消的重试。
func RetryCtx(ctx context.Context, fn func() error, delay time.Duration, attempts int) error {
	_, err := (&Retrier{Delay: delay, Attempts: attempts}).DoCtx(ctx, func() (struct{}, error) {
		return struct{}{}, fn()
	})
	return err
}
