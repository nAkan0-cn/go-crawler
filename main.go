package main

import (
	"fmt"
	"time"
)

func main() {
	urls := []string{
		"http://localhost:8080/fast",
		"http://localhost:8080/slow",
		"http://localhost:8080/slow",
		"http://localhost:8080/slow",
		"http://localhost:8080/slow?ms=2000",
		"http://localhost:8080/error",
		"http://localhost:8080/big",
	}

	var choice int
	for {
		fmt.Println("请输入你要选择串行下载（1）还是并行下载（2）或是退出（3）")
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			start := time.Now()
			ans := DownloadAllSerial(urls)
			total := time.Since(start)
			printResults("串行", ans, total)
		case 2:
			start := time.Now()
			ans := DownloadAll(urls, 4)
			total := time.Since(start)
			printResults("并行", ans, total)
		case 3:
			return
		}
	}
}

func printResults(title string, results []Result, total time.Duration) {
	fmt.Printf("=== %s ===\n", title)

	ok, fail, totalBytes := 0, 0, 0
	for _, r := range results {
		if r.Err != nil {
			fmt.Printf("  [%d] %-42s 耗时=%8v  请求失败: %v\n",
				r.Index, r.URL, r.Duration.Round(time.Millisecond), r.Err)
		} else {
			fmt.Printf("  [%d] %-42s %3d  %8dB  耗时=%8v\n",
				r.Index, r.URL, r.StatusCode, r.Bytes, r.Duration.Round(time.Millisecond))
		}
	}

	for _, r := range results {
		// HTTP 500 不一定产生 Go error，但统计时仍然算失败。
		if r.Err != nil || r.StatusCode >= 400 {
			fail++
		} else {
			ok++
		}
		totalBytes += r.Bytes
	}

	fmt.Printf("成功 %d / 失败 %d，总字节 = %d，总耗时 = %v\n",
		ok, fail, totalBytes, total.Round(time.Millisecond))
}
