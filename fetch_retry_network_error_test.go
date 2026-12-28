package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"testing"
	"time"
)

// net.Pipe是进程内连接，不访问外网；设置读取期限后获得真实I/O超时。
func TestShouldRetryErrorNetworkKinds(t *testing.T) {
	reader, writer := net.Pipe()
	defer reader.Close()
	defer writer.Close()
	if err := reader.SetReadDeadline(time.Now().Add(15 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	_, ioErr := reader.Read(make([]byte, 1))
	var networkErr net.Error
	matched := errors.As(ioErr, &networkErr)
	if !matched || !networkErr.Timeout() || !errors.Is(ioErr, os.ErrDeadlineExceeded) {
		t.Fatalf("expected real I/O timeout, got %T: %v", ioErr, ioErr)
	}
	if errors.Is(ioErr, context.DeadlineExceeded) {
		t.Fatal("I/O timeout unexpectedly matches context.DeadlineExceeded")
	}
	t.Logf("real error=%T (%v); Is(context deadline)=false; Is(os I/O deadline)=true; net.Error.Timeout=true", ioErr, ioErr)
	var contextErr net.Error
	t.Logf("context deadline also implements net.Error=%v", errors.As(context.DeadlineExceeded, &contextErr))

	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"real_io_timeout", ioErr, true},
		{"wrapped_io_timeout", fmt.Errorf("download: %w", ioErr), true},
		{"network_non_timeout", &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("test non-timeout failure")}, false},
		{"wrapped_cancel", fmt.Errorf("download: %w", context.Canceled), false},
		{"cancel_has_priority_over_timeout_report", cancelTimeoutProbe{}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := shouldRetryError(tc.err); got != tc.want {
				t.Errorf("shouldRetryError(%v)=%v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

// cancelTimeoutProbe 既是取消、又报告自己超时，用来检查"取消优先"。
type cancelTimeoutProbe struct{}

func (cancelTimeoutProbe) Error() string   { return "timeout report wrapping cancellation" }
func (cancelTimeoutProbe) Unwrap() error   { return context.Canceled }
func (cancelTimeoutProbe) Timeout() bool   { return true }
func (cancelTimeoutProbe) Temporary() bool { return false }
