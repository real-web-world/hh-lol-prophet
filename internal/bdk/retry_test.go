package bdk

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestRetrierDoGeneric(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		attempts := 0
		r := Retrier{Delay: 100 * time.Millisecond, Attempts: 4}
		got, err := r.Do(func() (string, error) {
			attempts++
			if attempts < 3 {
				return "", errors.New("temporary")
			}
			return "ok", nil
		})
		if err != nil || got != "ok" || attempts != 3 {
			t.Fatalf("got (%q, %v), attempts=%d", got, err, attempts)
		}
	})
}

func TestRetrierDoCtxCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		r := Retrier{Delay: time.Second, Attempts: 5}
		go func() {
			synctest.Sleep(1500 * time.Millisecond)
			cancel()
		}()
		attempts := 0
		_, err := r.DoCtx(ctx, func() (int, error) {
			attempts++
			return 0, errors.New("fail")
		})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
		if attempts != 2 {
			t.Fatalf("expected 2 attempts before cancel, got %d", attempts)
		}
	})
}

func TestRetrierJitter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// 虚拟时钟下抖动不影响重试次数与结果
		attempts := 0
		r := Retrier{Delay: 50 * time.Millisecond, Attempts: 3, Jitter: true}
		val, err := r.Do(func() (int, error) {
			attempts++
			if attempts == 1 {
				return 0, errors.New("retry")
			}
			return 42, nil
		})
		if err != nil || val != 42 || attempts != 2 {
			t.Fatalf("got (%d, %v), attempts=%d", val, err, attempts)
		}
	})
}
