package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// AI提供验证辅助，等待变量/递增/循环位置的核心由本人编写。
// 记录实际请求时刻；时间上界带容差，用于检出错误的额外等待。
func TestFetchOneWithRetryBackoff(t *testing.T) {
	cases := []struct {
		name       string
		statuses   []int
		maxRetries int
		initial    time.Duration
		wantCalls  int
		readError  bool
	}{
		{name: "first_success_no_wait", statuses: []int{200}, maxRetries: 3, initial: 250 * time.Millisecond, wantCalls: 1},
		{name: "http404_no_wait", statuses: []int{404}, maxRetries: 3, initial: 250 * time.Millisecond, wantCalls: 1},
		{name: "zero_retries_no_wait", statuses: []int{500}, maxRetries: 0, initial: 250 * time.Millisecond, wantCalls: 1},
		{name: "read_error_no_wait", statuses: []int{500}, maxRetries: 3, initial: 250 * time.Millisecond, wantCalls: 1, readError: true},
		{name: "configured_30_60ms", statuses: []int{500, 500, 200}, maxRetries: 3, initial: 30 * time.Millisecond, wantCalls: 3},
		{name: "limit_has_no_tail_wait", statuses: []int{500}, maxRetries: 1, initial: 200 * time.Millisecond, wantCalls: 2},
		{name: "zero_interval", statuses: []int{500, 500, 200}, maxRetries: 2, initial: 0, wantCalls: 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requestTimes := make(chan time.Time, tc.maxRetries+1)
			attempt := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requestTimes <- time.Now()
				// 下载请求顺序执行；跨handler的计数由缓冲channel长度给出。
				index := len(requestTimes) - 1
				status := tc.statuses[len(tc.statuses)-1]
				if index < len(tc.statuses) {
					status = tc.statuses[index]
				}
				if tc.readError {
					w.Header().Set("Content-Length", "10")
				}
				w.WriteHeader(status)
				if tc.readError {
					fmt.Fprint(w, "x")
				} else {
					fmt.Fprint(w, "ok")
				}
			}))
			defer server.Close()
			start := time.Now()
			got := fetchOneWithRetry(server.URL, "", tc.maxRetries, tc.initial)
			elapsed := time.Since(start)
			actualCalls := len(requestTimes)
			starts := make([]time.Time, 0, actualCalls)
			for attempt = 0; attempt < actualCalls; attempt++ {
				starts = append(starts, <-requestTimes)
			}
			offsets := make([]time.Duration, len(starts))
			for j := range starts {
				offsets[j] = starts[j].Sub(start)
			}
			t.Logf("初始间隔=%v，请求时刻偏移=%v，Duration=%v", tc.initial, offsets, got.Duration)
			if actualCalls != tc.wantCalls {
				t.Errorf("实际%d次请求，预期%d次", actualCalls, tc.wantCalls)
			}
			if got.URL != server.URL {
				t.Errorf("最终结果URL丢失：%q", got.URL)
			}
			if tc.readError {
				if !errors.Is(got.Err, io.ErrUnexpectedEOF) {
					t.Errorf("应保留非截止的读取错误，实际%v", got.Err)
				}
			} else if got.Err != nil {
				t.Errorf("HTTP响应不应出现错误：%v", got.Err)
			}
			wantStatus := tc.statuses[len(tc.statuses)-1]
			if got.StatusCode != wantStatus {
				t.Errorf("最终状态%d，预期%d", got.StatusCode, wantStatus)
			}
			if len(starts) > 0 && starts[0].Sub(start) > 150*time.Millisecond {
				t.Errorf("首次请求不应等待，实际发出前耗时%v", starts[0].Sub(start))
			}
			expectedGap, expectedTotal := tc.initial, time.Duration(0)
			for j := 1; j < tc.wantCalls; j++ {
				expectedTotal += expectedGap
				if j < len(starts) {
					gap := starts[j].Sub(starts[j-1])
					if gap < expectedGap-10*time.Millisecond || gap > expectedGap+40*time.Millisecond {
						t.Errorf("第%d次请求前间隔%v，预期约%v", j+1, gap, expectedGap)
					}
				}
				expectedGap *= 2
			}
			if got.Duration < expectedTotal-10*time.Millisecond || got.Duration > elapsed || elapsed > expectedTotal+150*time.Millisecond {
				t.Errorf("等待总和应约%v且无首次/收尾多等，实际Duration=%v、外层=%v", expectedTotal, got.Duration, elapsed)
			}
		})
	}
}
