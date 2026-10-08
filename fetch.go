package main

import "sync"

func DownloadAll(urls []string, workers int) []Result {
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
				r := fetchOneWithContext(urls[i])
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
