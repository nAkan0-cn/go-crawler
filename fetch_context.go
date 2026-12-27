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
func fetchOneWithContext(url string, path string) Result {
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout) //这行目的为创造一个带截止时间的context，ctx可以理解为一个500ms发出取消通知的一个通知卡，cancel为发出取消通知的函数
	// 请求提前完成时也要清理 context 的计时资源。
	defer cancel() //函数退出时取消 ctx，并释放相关计时资源。

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil) //这行的目的才是创建一个带有500ms期限ctx的请求
	if err != nil {
		return Result{URL: url, Err: err, Duration: time.Since(start)}
	}

	resp, err := http.DefaultClient.Do(req) //这行的目的为发送/执行请求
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

	n, err := io.Copy(io.Discard, resp.Body)
	return Result{
		URL:        url,
		StatusCode: resp.StatusCode,
		Bytes:      int(n),
		Err:        err,
		Duration:   time.Since(start),
		Path:       "",
	}
}
