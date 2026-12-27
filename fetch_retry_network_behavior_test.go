package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

// 本人经需求/API讲解后首版调用与五项断言正确；辅助传输由AI提供，不访问外网。
// 2026-10-15：18:59:03保存版目标测试实际通过；尝试2次，其中重试1次。
func TestFetchOneWithRetryNetworkTimeoutThenSuccess(t *testing.T) {

	// 安装受控传输后验证网络超时后成功；测试结束自动恢复默认客户端。

	probe := installRetryNetworkTransport(t, false)

	r := fetchOneWithRetry("http://retry.test/item", "", 2, 0)

	if probe.calls.Load() != 2 {
		t.Errorf("尝试次数不符合预期，期望尝试:2次，实际尝试:%v次", probe.calls.Load())
	}
	if r.Err != nil {
		t.Errorf("最后的Err不符合预期，期望Err:nil,实际Err:%v", r.Err)
	}
	if r.StatusCode != 200 {
		t.Errorf("最终的状态码不符合预期，期望状态码:200,实际状态码:%v", r.StatusCode)
	}
	if r.Bytes != 5 {
		t.Errorf("最终的字节数不符合预期，期望字节数:5,实际字节数:%v", r.Bytes)
	}
	if r.URL != "http://retry.test/item" {
		t.Errorf("最终URL不符合预期，期望URL:http://retry.test/item,实际URL:%v", r.URL)
	}
	if r.Attempts != 2 {
		t.Errorf("尝试次数不符合预期，期望尝试次数:2,实际尝试次数%v", r.Attempts)
	}
}

// installRetryNetworkTransport 暂时把默认客户端换为可控传输，测试结束自动还原。
// false：第一次返回非context的I/O超时，此后返回200和hello。
// true：每次均返回同一个I/O超时。调用次数通过probe.calls.Load()读取。
// 使用该辅助的测试不调用t.Parallel，因为要临时替换http.DefaultClient。
func installRetryNetworkTransport(t *testing.T, alwaysTimeout bool) *retryNetworkTransportProbe {
	t.Helper()
	probe := &retryNetworkTransportProbe{
		alwaysTimeout: alwaysTimeout,
		timeoutErr:    &net.OpError{Op: "read", Net: "tcp", Err: os.ErrDeadlineExceeded},
	}
	original := http.DefaultClient
	http.DefaultClient = &http.Client{Transport: probe}
	t.Cleanup(func() { http.DefaultClient = original })
	return probe
}

type retryNetworkTransportProbe struct {
	calls         atomic.Int32
	alwaysTimeout bool
	timeoutErr    error
}

// RoundTrip完成一次受控HTTP事务；计数使用原子操作，满足传输接口并发安全要求。
func (p *retryNetworkTransportProbe) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		defer req.Body.Close()
	}
	attempt := p.calls.Add(1)
	if p.alwaysTimeout || attempt == 1 {
		return nil, p.timeoutErr
	}
	return &http.Response{
		StatusCode:    http.StatusOK,
		Header:        make(http.Header),
		Body:          io.NopCloser(strings.NewReader("hello")),
		ContentLength: 5,
		Request:       req,
	}, nil
}

// AI补充边界验证；上方超时后成功测试的调用及五项断言由本人实现。
func TestFetchOneWithRetryNetworkErrorBoundaries(t *testing.T) {
	ordinaryNetworkErr := &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("test non-timeout failure")}
	cases := []struct {
		name       string
		maxRetries int
		failure    error
		wantCalls  int32
	}{
		{"persistent_timeout_bounded", 2, nil, 3},
		{"zero_retries_preserves_timeout", 0, nil, 1},
		{"wrapped_cancel_stops", 2, fmt.Errorf("request stopped: %w", context.Canceled), 1},
		{"cancel_has_priority_stops", 2, cancelTimeoutProbe{}, 1},
		{"non_timeout_network_error_stops", 2, ordinaryNetworkErr, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			probe := installRetryNetworkTransport(t, true)
			if tc.failure != nil {
				probe.timeoutErr = tc.failure
			}
			url := "http://retry.test/item"
			got := fetchOneWithRetry(url, "", tc.maxRetries, 0)
			if probe.calls.Load() != tc.wantCalls {
				t.Errorf("attempts=%d, want %d", probe.calls.Load(), tc.wantCalls)
			}
			// AI新增：核对返回计数，不能只检查辅助实际调用次数。
			if got.Attempts != int(tc.wantCalls) {
				t.Errorf("returned Attempts=%d, want %d", got.Attempts, tc.wantCalls)
			}
			if !errors.Is(got.Err, probe.timeoutErr) {
				t.Errorf("last error=%v, want wrapped %v", got.Err, probe.timeoutErr)
			}
			if got.URL != url || got.StatusCode != 0 || got.Bytes != 0 {
				t.Errorf("last result lost fields: URL=%q status=%d bytes=%d", got.URL, got.StatusCode, got.Bytes)
			}
			t.Logf("attempts=%d, final error=%v", probe.calls.Load(), got.Err)
		})
	}
}
