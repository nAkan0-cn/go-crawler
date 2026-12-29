package main

import (
	"fmt"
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

// DownloadAllSerial 一个一个下载，用来和 DownloadAll 比时间。
func DownloadAllSerial(urls []string, dir string) []Result {
	results := make([]Result, 0, len(urls))
	for i, url := range urls {
		if dir != "" {
			path := filepath.Join(dir, fmt.Sprintf("%03d.html", i))
			r := store(urls[i], i, path, defaultMaxRetries, defaultInitialBackoff)
			results = append(results, r)
			continue
		}
		r := fetchOneWithRetry(url, "", defaultMaxRetries, defaultInitialBackoff)
		r.Index = i
		results = append(results, r)
	}
	return results
}
