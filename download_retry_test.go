package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSummarizeResultsMixed(t *testing.T) {

	results := []Result{
		{StatusCode: 200, Err: nil, Bytes: 10, Attempts: 1},
		{StatusCode: 200, Err: nil, Bytes: 20, Attempts: 2},
		{StatusCode: 503, Err: nil, Bytes: 5, Attempts: 3},
		{StatusCode: 0, Err: fmt.Errorf("测试请求错误"), Bytes: 0, Attempts: 1},
	}
	got := summarizeResults(results)

	if got.Success != 2 {
		t.Errorf("成功下载数量不符合预期,期望：2,实际:%v", got.Success)
	}
	if got.Failed != 2 {
		t.Errorf("下载失败数量不符合预期,期望:2,实际:%v", got.Failed)
	}
	if got.TotalBytes != 35 {
		t.Errorf("下载合计字节数不符合预期,期望下载字节数:35,实际下载字节数:%v", got.TotalBytes)
	}
	if got.TotalAttempts != 7 {
		t.Errorf("总共的尝试次数不符合预期，期望总共尝试次数:7，实际总尝试次数:%v", got.TotalAttempts)
	}
	if got.RetriedTasks != 2 {
		t.Errorf("总共的重试任务不符合预期，期望总共重试任务:2,实际总共重试任务:%v", got.RetriedTasks)
	}
}

// AI提供接入验证辅助；共享配置与两处调用由本人在需求讲解后修改。
// 通过真实下载入口检查请求次数、最后结果、重复URL的Index和worker上限。
func TestDownloadRetryIntegration(t *testing.T) {
	cases := []struct {
		name     string
		download func([]string) []Result
		limit    int64
	}{
		{"serial", func(urls []string) []Result { return DownloadAllSerial(urls, "") }, 1},
		{"workers_2", func(urls []string) []Result { return DownloadAll(urls, 2, "") }, 2},
		{"workers_0_fallback", func(urls []string) []Result { return DownloadAll(urls, 0, "") }, 1},
		{"workers_negative_fallback", func(urls []string) []Result { return DownloadAll(urls, -2, "") }, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			counts := make(map[string]int)
			var active, peak atomic.Int64
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				current := active.Add(1)
				defer active.Add(-1)
				for old := peak.Load(); current > old; old = peak.Load() {
					if peak.CompareAndSwap(old, current) {
						break
					}
				}
				mu.Lock()
				counts[r.URL.Path]++
				attempt := counts[r.URL.Path]
				mu.Unlock()
				time.Sleep(40 * time.Millisecond)
				switch r.URL.Path {
				case "/retry":
					if attempt == 1 {
						w.WriteHeader(http.StatusInternalServerError)
						fmt.Fprint(w, "first-failure")
						return
					}
					fmt.Fprint(w, "recovered")
				case "/always":
					w.WriteHeader(http.StatusServiceUnavailable)
					fmt.Fprintf(w, "failed-%d", attempt)
				case "/missing":
					w.WriteHeader(http.StatusNotFound)
					fmt.Fprint(w, "missing")
				case "/ok":
					fmt.Fprint(w, "ok")
				default:
					t.Errorf("unexpected request: %s", r.URL.Path)
				}
			}))
			defer server.Close()
			paths := []string{"/retry", "/ok", "/always", "/missing", "/ok", "invalid"}
			urls := make([]string, len(paths))
			for i, path := range paths {
				urls[i] = server.URL + path
			}
			urls[5] = "://bad"
			start := time.Now()
			got := tc.download(urls)
			elapsed := time.Since(start)
			if len(got) != len(urls) {
				t.Fatalf("got %d results, want %d", len(got), len(urls))
			}
			statuses := []int{200, 200, 503, 404, 200, 0}
			bodies := []string{"recovered", "ok", "failed-3", "missing", "ok", ""}
			wantAttempts := []int{2, 1, 3, 1, 1, 1} // AI新增：每个输入单独计数，非法URL也算一次调用。
			for i, result := range got {
				if result.Index != i || result.URL != urls[i] {
					t.Errorf("result[%d]: Index=%d URL=%q, want input position/URL", i, result.Index, result.URL)
				}
				if result.StatusCode != statuses[i] || result.Bytes != len(bodies[i]) {
					t.Errorf("result[%d]: status=%d bytes=%d, want status=%d bytes=%d", i, result.StatusCode, result.Bytes, statuses[i], len(bodies[i]))
				}
				if result.Attempts != wantAttempts[i] {
					t.Errorf("result[%d]: Attempts=%d, want %d", i, result.Attempts, wantAttempts[i])
				}
				if (result.Err != nil) != (i == 5) {
					t.Errorf("result[%d]: unexpected Err=%v", i, result.Err)
				}
				if result.Duration < 0 || result.Duration > elapsed {
					t.Errorf("result[%d]: Duration=%v outside total=%v", i, result.Duration, elapsed)
				}
			}
			// 留10ms时钟容差；检出只返回最后一次请求耗时或漏掉配置等待。
			if got[0].Duration < 170*time.Millisecond || got[2].Duration < 410*time.Millisecond {
				t.Errorf("whole retry Duration too short: retry=%v always=%v", got[0].Duration, got[2].Duration)
			}
			mu.Lock()
			for path, want := range map[string]int{"/retry": 2, "/ok": 2, "/always": 3, "/missing": 1} {
				if counts[path] != want {
					t.Errorf("%s requests=%d, want %d", path, counts[path], want)
				}
			}
			mu.Unlock()
			if peak.Load() < 1 || peak.Load() > tc.limit {
				t.Errorf("active request peak=%d, want 1..%d", peak.Load(), tc.limit)
			}
			t.Logf("active peak=%d, retry duration=%v, always duration=%v, total=%v", peak.Load(), got[0].Duration, got[2].Duration, elapsed)
		})
	}
}

func TestDownloadRetryEmptyInput(t *testing.T) {
	for _, urls := range [][]string{nil, {}} {
		if got := DownloadAllSerial(urls, ""); len(got) != 0 {
			t.Errorf("serial empty input: %v", got)
		}
		for _, workers := range []int{-1, 0, 2} {
			if got := DownloadAll(urls, workers, ""); len(got) != 0 {
				t.Errorf("workers=%d empty input: %v", workers, got)
			}
		}
	}
}

// AI提供汇总边界验证；统计核心与待补的Mixed代表测试由本人编写。
func TestSummarizeResultsBoundaries(t *testing.T) {
	cases := []struct {
		name    string
		results []Result
		want    DownloadSummary
	}{
		{
			name:    "nil_input",
			results: nil,
			want:    DownloadSummary{},
		},
		{
			name:    "empty_input",
			results: []Result{},
			want:    DownloadSummary{},
		},
		{
			name: "all_success_first_attempt",
			results: []Result{
				{StatusCode: 200, Bytes: 10, Attempts: 1},
				{StatusCode: 204, Attempts: 1},
			},
			want: DownloadSummary{Success: 2, TotalBytes: 10, TotalAttempts: 2},
		},
		{
			name: "failure_bytes_and_request_error",
			results: []Result{
				{StatusCode: 503, Bytes: 5, Attempts: 3},
				{StatusCode: 200, Bytes: 2, Attempts: 1, Err: fmt.Errorf("test response read failure")},
			},
			want: DownloadSummary{Failed: 2, TotalBytes: 7, TotalAttempts: 4, RetriedTasks: 1},
		},
		{
			name: "duplicate_url_inputs_are_separate_tasks",
			results: []Result{
				{URL: "http://summary.test/same", StatusCode: 200, Bytes: 3, Attempts: 2},
				{URL: "http://summary.test/same", StatusCode: 503, Bytes: 5, Attempts: 3},
			},
			want: DownloadSummary{Success: 1, Failed: 1, TotalBytes: 8, TotalAttempts: 5, RetriedTasks: 2},
		},
		{
			name:    "http404_without_go_error_is_failure",
			results: []Result{{StatusCode: 404, Bytes: 7, Attempts: 1}},
			want:    DownloadSummary{Failed: 1, TotalBytes: 7, TotalAttempts: 1},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := summarizeResults(tc.results)
			if got != tc.want {
				t.Errorf("summary=%+v, want %+v", got, tc.want)
			}
		})
	}
}
