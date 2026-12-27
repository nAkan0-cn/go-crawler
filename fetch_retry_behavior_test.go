package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// AI提供验证辅助代码；fetchOneWithRetry核心逻辑由本人在教学后编写。
// 本阶段HTTP5xx和单次截止时间可重试；非截止的请求或正文错误先停止。
func TestFetchOneWithRetryHTTPResponse(t *testing.T) {
	cases := []struct {
		name       string
		statuses   []int
		maxRetries int
		wantCalls  int
		wantStatus int
	}{
		{name: "success_first", statuses: []int{200}, maxRetries: 3, wantCalls: 1, wantStatus: 200},
		{name: "success_third", statuses: []int{500, 500, 200}, maxRetries: 3, wantCalls: 3, wantStatus: 200},
		{name: "always_500", statuses: []int{500}, maxRetries: 3, wantCalls: 4, wantStatus: 500},
		{name: "http404_stops", statuses: []int{404}, maxRetries: 3, wantCalls: 1, wantStatus: 404},
		{name: "zero_retries", statuses: []int{500}, maxRetries: 0, wantCalls: 1, wantStatus: 500},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				attempt := int(calls.Add(1))
				status := tc.statuses[len(tc.statuses)-1]
				if attempt <= len(tc.statuses) {
					status = tc.statuses[attempt-1]
				}
				w.WriteHeader(status)
				// 第几次请求就返回几个字节，可检出返回旧结果的错误。
				fmt.Fprint(w, strings.Repeat("x", attempt))
			}))
			defer server.Close()
			start := time.Now()
			got := fetchOneWithRetry(server.URL, "", tc.maxRetries, 0)
			elapsed := time.Since(start)
			if int(calls.Load()) != tc.wantCalls {
				t.Errorf("请求次数：实际%d，预期%d", calls.Load(), tc.wantCalls)
			}
			// AI新增：成功提前结束、HTTP失败耗尽和0重试都应保留实际次数。
			if got.Attempts != tc.wantCalls {
				t.Errorf("returned Attempts=%d, want %d", got.Attempts, tc.wantCalls)
			}
			if got.Err != nil {
				t.Errorf("应正常收到HTTP响应，实际错误：%v", got.Err)
			}
			if got.StatusCode != tc.wantStatus {
				t.Errorf("最终状态：实际%d，预期%d", got.StatusCode, tc.wantStatus)
			}
			if got.Bytes != tc.wantCalls {
				t.Errorf("最后一轮字节数：实际%d，预期%d", got.Bytes, tc.wantCalls)
			}
			if got.URL != server.URL {
				t.Errorf("URL：实际%q，预期%q", got.URL, server.URL)
			}
			if got.Duration < 0 || got.Duration > elapsed {
				t.Errorf("Duration应在[0, 外层调用耗时]内，实际%v，外层%v", got.Duration, elapsed)
			}
		})
	}
}

func TestFetchOneWithRetryInvalidURL(t *testing.T) {
	got := fetchOneWithRetry("://bad", "", 3, 0)
	if got.Err == nil {
		t.Error("非法URL应返回错误")
	}
	if got.Attempts != 1 {
		t.Errorf("invalid URL Attempts=%d, want 1", got.Attempts)
	}
	if got.URL != "://bad" {
		t.Errorf("应保留原URL，实际%q", got.URL)
	}
}

// HTTP500且非截止的正文读取错误出现时，错误停止规则优先，不因500继续重试。
func TestFetchOneWithRetryReadErrorStopsCurrentStage(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Length", "10")
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "x")
	}))
	defer server.Close()
	got := fetchOneWithRetry(server.URL, "", 3, 0)
	if calls.Load() != 1 {
		t.Errorf("正文读取错误应停止当前阶段重试，实际请求%d次", calls.Load())
	}
	if got.Attempts != 1 {
		t.Errorf("body read failure Attempts=%d, want 1", got.Attempts)
	}
	if !errors.Is(got.Err, io.ErrUnexpectedEOF) {
		t.Errorf("应有正文读取错误，实际%v", got.Err)
	}
	if got.StatusCode != 500 || got.Bytes != 1 || got.URL != server.URL {
		t.Errorf("应保留失败结果的状态500/已读1字节/URL，实际%+v", got)
	}
}

func TestFetchOneWithRetryTotalDuration(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		time.Sleep(40 * time.Millisecond)
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "x")
	}))
	defer server.Close()
	start := time.Now()
	got := fetchOneWithRetry(server.URL, "", 2, 0)
	elapsed := time.Since(start)
	if calls.Load() != 3 || got.Err != nil || got.StatusCode != 500 {
		t.Fatalf("应完成3轮正常HTTP500响应，实际请求%d次，结果%+v", calls.Load(), got)
	}
	// 3轮各等待40ms，110ms下限留容差，可检出只返回末轮约40ms的Duration。
	if got.Duration < 110*time.Millisecond || got.Duration > elapsed {
		t.Errorf("Duration应覆盖3轮且不超过外层调用：实际%v，外层%v", got.Duration, elapsed)
	}
}
