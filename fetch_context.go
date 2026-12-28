package main

import (
	"context"
	"io"
	"net/http"
	"time"
)

// requestTimeout 是一次请求最多等多久。
const requestTimeout = 500 * time.Millisecond

// fetchOneWithContext 请求一次 url。path 不为空、状态码是 200 时，把内容存成 path；其他情况读完就扔，只数字节。
// 期限管着整个过程：发请求、等响应、读内容，哪一步超时都会停。
func fetchOneWithContext(url string, path string) Result {
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel() // 提前完成时也要释放计时器

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Result{URL: url, Err: err, Duration: time.Since(start)}
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Result{URL: url, Err: err, Duration: time.Since(start)}
	}
	defer resp.Body.Close()

	if path != "" && resp.StatusCode == http.StatusOK {
		n, err1 := saveBody(path, resp.Body)
		if err1 != nil {
			return Result{
				URL:        url,
				StatusCode: resp.StatusCode,
				Bytes:      int(n),
				Err:        err1,
				Duration:   time.Since(start),
				Path:       "",
			}
		}
		return Result{
			URL:        url,
			StatusCode: resp.StatusCode,
			Bytes:      int(n),
			Err:        err1,
			Duration:   time.Since(start),
			Path:       path,
		}
	}

	n, err1 := io.Copy(io.Discard, resp.Body)
	return Result{
		URL:        url,
		StatusCode: resp.StatusCode,
		Bytes:      int(n),
		Err:        err1,
		Duration:   time.Since(start),
		Path:       "",
	}
}
