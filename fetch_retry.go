package main

import (
	"context"
	"errors"
	"net"
	"time"
)

const (
	defaultMaxRetries    = 2
	defaultInitiaBackoff = 100 * time.Millisecond
)

// shouldRetryHTTPStatus 判断这个状态码要不要重试：只有 500～599（服务器出错）才重试。
func shouldRetryHTTPStatus(statusCode int) bool {

	if statusCode >= 200 && statusCode <= 499 || statusCode == 600 {
		return false
	}
	if statusCode >= 500 && statusCode <= 599 {
		return true
	}
	return false
}

// shouldRetryError 判断这个错误要不要重试：超时才重试。
// 主动取消和其他错误都不重试；取消排在前面判断，外面包了一层的错误也认得出来。
func shouldRetryError(err error) bool {

	var netErr net.Error
	match := errors.As(err, &netErr)

	if err == nil {
		return false
	}

	if errors.Is(err, context.Canceled) {
		return false
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	if match && netErr.Timeout() {
		return true
	}
	return false
}

// fetchOneWithRetry 下载一个网址，失败了最多重试 maxRetries 次，所以最多请求 maxRetries+1 次。
// 第一次马上请求，之后每次重试前先等一会儿：initialBackoff、它的 2 倍、4 倍……
// 返回最后一次的结果；Duration 是从头到尾的总时间，Attempts 是一共请求了几次。
func fetchOneWithRetry(url string, path string, maxRetries int, initialBackoff time.Duration) Result {

	atttemps := 0
	var last Result
	start := time.Now()
	wait := 1 // 等待时间的倍数，每次翻倍

	for i := 1; i <= maxRetries+1; i++ {

		if i == 1 { // 第一次不用等
		} else {
			d := initialBackoff * time.Duration(wait)
			time.Sleep(d)
			wait *= 2
		}
		last = fetchOneWithContext(url, path)
		atttemps++
		last.Attempts = atttemps

		if last.Err != nil {
			if shouldRetryError(last.Err) {
				continue
			}
			break
		}

		if shouldRetryHTTPStatus(last.StatusCode) {
			continue
		} else {
			break
		}
	}
	last.Duration = time.Since(start)
	return last
}
