package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// AI提供实际请求验证；重试判断和循环核心仍由本人编写。
// 慢轮等待请求context被客户端取消，避免服务端固定睡眠继续拖长测试收尾。
func TestFetchOneWithRetryDeadline(t *testing.T) {
	cases := []struct {
		name            string
		timeoutAttempts int
		maxRetries      int
		wantCalls       int
		wantDeadline    bool
	}{
		{name: "first_timeout_then_success", timeoutAttempts: 1, maxRetries: 1, wantCalls: 2, wantDeadline: false},
		{name: "always_timeout_bounded", timeoutAttempts: 3, maxRetries: 2, wantCalls: 3, wantDeadline: true},
		{name: "zero_retries_timeout", timeoutAttempts: 1, maxRetries: 0, wantCalls: 1, wantDeadline: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				attempt := int(calls.Add(1))
				if attempt <= tc.timeoutAttempts {
					<-r.Context().Done()
					return
				}
				w.WriteHeader(http.StatusOK)
				fmt.Fprint(w, "ok")
			}))
			defer server.Close()
			start := time.Now()
			got := fetchOneWithRetry(server.URL, "", tc.maxRetries, 0)
			elapsed := time.Since(start)
			if int(calls.Load()) != tc.wantCalls {
				t.Errorf("实际请求%d次，预期%d次", calls.Load(), tc.wantCalls)
			}
			if got.URL != server.URL {
				t.Errorf("最终结果应保留URL，实际%q，预期%q", got.URL, server.URL)
			}
			if tc.wantDeadline {
				if !errors.Is(got.Err, context.DeadlineExceeded) {
					t.Errorf("次数用尽应保留截止时间错误，实际%v", got.Err)
				}
				if got.StatusCode != 0 || got.Bytes != 0 {
					t.Errorf("无响应的超时结果状态/字节应为0，实际%+v", got)
				}
			} else if got.Err != nil || got.StatusCode != 200 || got.Bytes != 2 {
				t.Errorf("应返回最后一次200/2字节/无错误的结果，实际%+v", got)
			}
			expectedSlowAttempts := tc.timeoutAttempts
			if expectedSlowAttempts > tc.wantCalls {
				expectedSlowAttempts = tc.wantCalls
			}
			minimumDuration := time.Duration(expectedSlowAttempts)*requestTimeout - 80*time.Millisecond
			if got.Duration < minimumDuration || got.Duration > elapsed {
				t.Errorf("总Duration应在[%v,%v]内，实际%v", minimumDuration, elapsed, got.Duration)
			}
		})
	}
}

// 先500再不可重试的正文读取错误，仍应返回最后结果并统计整次调用。
func TestFetchOneWithRetryNonRetryErrorTotalDuration(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempt := calls.Add(1)
		if attempt == 1 {
			time.Sleep(60 * time.Millisecond)
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, "first")
			return
		}
		w.Header().Set("Content-Length", "10")
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "x")
	}))
	defer server.Close()
	start := time.Now()
	got := fetchOneWithRetry(server.URL, "", 3, 0)
	elapsed := time.Since(start)
	if calls.Load() != 2 {
		t.Errorf("不可重试错误应在第二次结束，实际%d次", calls.Load())
	}
	if !errors.Is(got.Err, io.ErrUnexpectedEOF) || got.URL != server.URL || got.StatusCode != 500 || got.Bytes != 1 {
		t.Errorf("应保留最后一次500/已读1字节/读取错误/URL，实际%+v", got)
	}
	if got.Duration < 50*time.Millisecond || got.Duration > elapsed {
		t.Errorf("总耗时应包括第一轮60ms，实际Duration=%v，外层=%v", got.Duration, elapsed)
	}
}
