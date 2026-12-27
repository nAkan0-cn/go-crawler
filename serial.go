package main

import (
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"time"
)

// Result 记录一个 URL 的下载结果。Index 用于保持输出顺序。
// Attempts由重试入口记录实际单次下载调用次数，含首次；直接调用单次下载不累加它。
type Result struct {
	Index      int
	URL        string
	StatusCode int
	Bytes      int
	Err        error
	Duration   time.Duration
	Attempts   int
	Path       string
}

// fetchOne 是 select + time.After 的学习对照版。
// 它限制调用方的等待时间，但不会取消后台的 HTTP 请求。
// 串行和并发下载实际使用fetchOneWithRetry，每轮内部复用fetchOneWithContext。
func fetchOne(url string) Result {
	start := time.Now()
	// 一次请求只发送一个结果。即使调用方已经超时返回，后台也能发送后退出。
	// 这个缓冲区不能停止仍在进行的 HTTP 请求。
	resultCh := make(chan Result, 1)

	go func() {
		resp, err := http.Get(url)
		if err != nil {
			resultCh <- Result{URL: url, Err: err, Duration: time.Since(start)}
			return
		}
		defer resp.Body.Close()

		n, err := io.Copy(io.Discard, resp.Body)
		resultCh <- Result{
			URL:        url,
			StatusCode: resp.StatusCode,
			Bytes:      int(n),
			Err:        err,
			Duration:   time.Since(start),
		}
	}()

	select {
	case result := <-resultCh:
		return result
	case <-time.After(requestTimeout):
		return Result{
			URL:      url,
			Err:      fmt.Errorf("fetch timeout (%v)", requestTimeout),
			Duration: time.Since(start),
		}
	}
}

// DownloadAllSerial 按输入顺序下载，使用共享重试配置并由调用层填写Index。
// 2026-10-14：本人按配置/参数讲解接入，首版正确；AI入口用例与完整test/vet/build通过。
func DownloadAllSerial(urls []string, dir string) []Result {
	results := make([]Result, 0, len(urls))
	for i, url := range urls {
		if dir != "" {
			r := fetchOneWithRetry(url, filepath.Join(dir, fmt.Sprintf("%03d.html", i)), defaultMaxRetries, defaultInitiaBackoff)
			r.Index = i
			results = append(results, r)
			continue
		}
		r := fetchOneWithRetry(url, "", defaultMaxRetries, defaultInitiaBackoff)
		r.Index = i
		results = append(results, r)
	}
	return results
}
