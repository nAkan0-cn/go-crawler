package main

import (
	"context"
	"io"
	"net/http"
	"time"
)

// requestTimeout 是每次下载的超时上限，两个超时版本共用此设置。
const requestTimeout = 500 * time.Millisecond

// fetchOneWithContext 是实际使用的单次下载函数。
// context 的期限覆盖请求发送、等待响应和读取响应体。
func fetchOneWithContext(url string) Result {
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	// 请求提前完成时也要清理 context 的计时资源。
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Result{URL: url, Err: err, Duration: time.Since(start)}
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Result{URL: url, Err: err, Duration: time.Since(start)}
	}
	defer resp.Body.Close()

	n, err := io.Copy(io.Discard, resp.Body)
	return Result{
		URL:        url,
		StatusCode: resp.StatusCode,
		Bytes:      int(n),
		Err:        err,
		Duration:   time.Since(start),
	}
}
