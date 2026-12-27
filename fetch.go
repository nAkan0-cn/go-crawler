package main

import (
	"fmt"
	"path/filepath"
	"sync"
)

// DownloadAll 在worker内完成当前URL的重试/等待，再领取下一任务。
// 调用层填写Index、收集层按Index保持输入顺序；workers<=0仍按1处理。
// 2026-10-14：本人按讲解首版接入正确，AI入口/空输入与race检查通过。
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
					r := fetchOneWithRetry(urls[i], filepath.Join(dir, fmt.Sprintf("%03d.html", i)), defaultMaxRetries, defaultInitiaBackoff)
					r.Index = i
					results <- r
					continue
				}
				r := fetchOneWithRetry(urls[i], "", defaultMaxRetries, defaultInitiaBackoff)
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
