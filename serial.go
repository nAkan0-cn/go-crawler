package main

import (
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"time"
)

// Result 是一个网址的下载结果。Index 是它在输入里的位置，Attempts 是一共请求了几次，Path 是存到了哪里（没存就是空的）。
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

// fetchOne 用 select 和 time.After 做超时，留着和 fetchOneWithContext 对照：
// 它到时间只是不再等了，后台的请求还在继续；用 ctx 才能让请求真正停下。实际下载不用它。
func fetchOne(url string) Result {
	start := time.Now()
	// 容量是 1：调用方已经超时走了，后台也能把结果放进去再退出，不会一直卡住。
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

// DownloadAllSerial 一个一个下载，用来和 DownloadAll 比时间。
func DownloadAllSerial(urls []string, dir string) []Result {
	results := make([]Result, 0, len(urls))
	for i, url := range urls {
		if dir != "" {
			path := filepath.Join(dir, fmt.Sprintf("%03d.html", i))
			r := store(urls[i], i, path, defaultMaxRetries, defaultInitiaBackoff)
			results = append(results, r)
			continue
		}
		r := fetchOneWithRetry(url, "", defaultMaxRetries, defaultInitiaBackoff)
		r.Index = i
		results = append(results, r)
	}
	return results
}
