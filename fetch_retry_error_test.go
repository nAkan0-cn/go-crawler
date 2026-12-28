package main

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

// fmt.Errorf 的 %w 会保留原来的错误，只用 == 比较认不出来。
func TestShouldRetryError(t *testing.T) {
	wrappedDeadline := fmt.Errorf("download: %w", context.DeadlineExceeded)
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "deadline", err: context.DeadlineExceeded, want: true},
		{name: "wrapped_deadline", err: wrappedDeadline, want: true},
		{name: "nested_deadline", err: fmt.Errorf("request: %w", wrappedDeadline), want: true},
		{name: "canceled", err: context.Canceled, want: false},
		{name: "other_error", err: errors.New("unrelated error"), want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := shouldRetryError(tc.err); got != tc.want {
				t.Errorf("shouldRetryError(%v)=%v, want %v", tc.err, got, tc.want)
			}
		})
	}
}
