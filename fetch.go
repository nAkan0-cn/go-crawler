package main

import (
	"fmt"
	"path/filepath"
	"sync"
	"time"
)

// DownloadAll 用 workers 个 goroutine 同时下载，结果和 urls 的顺序一样；workers 小于 1 时按 1 算。
// dir 不为空时，第 i 个网址存成 dir 里的 000.html、001.html……用编号是因为网址会重复，还可能带文件名不允许的字符。
func DownloadAll(urls []string, workers int, dir string) []Result {
	if workers <= 0 {
		workers = 1
	}

	jobs := make(chan int, len(urls))
	results := make(chan Result, len(urls))

	var wg sync.WaitGroup
	for w := 1; w <= workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if dir != "" {
					path := filepath.Join(dir, fmt.Sprintf("%03d.html", i))
					r := store(urls[i], i, path, defaultMaxRetries, defaultInitialBackoff)
					results <- r
					continue
				}
				r := fetchOneWithRetry(urls[i], "", defaultMaxRetries, defaultInitialBackoff)
				r.Index = i
				results <- r
			}
		}()
	}

	go func() {
		for i := range urls {
			jobs <- i
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	res := make([]Result, len(urls))
	for r := range results {
		res[r.Index] = r
	}
	return res
}

// store 下载一个网址，存成 path，并记下它的位置。
func store(url string, i int, path string, maxTry int, backoff time.Duration) Result {
	r := fetchOneWithRetry(url, path, maxTry, backoff)
	r.Index = i
	return r
}
