package main

import (
	"fmt"
	"log"
	"os"
	"time"
)

type DownloadSummary struct {
	Success       int //成功任务数
	Failed        int //失败任务数
	TotalBytes    int //各条最终结果的 Bytes 总和，包含失败时已读到的字节
	TotalAttempts int //各条结果的 Attempts 总和
	RetriedTasks  int //Attempts > 1 的任务条数
}

func countRecoveredTasks(result []Result) int {

	count := 0

	for _, res := range result {
		if res.Attempts > 1 && res.Err == nil && res.StatusCode < 400 {
			count++
		}
	}
	return count
}

func summarizeResults(results []Result) DownloadSummary {

	sum := DownloadSummary{}
	tB := 0
	tA := 0
	rT := 0

	if len(results) == 0 {
		return DownloadSummary{}
	}

	for _, result := range results {

		if result.Err != nil || result.StatusCode >= 400 {
			sum.Failed++
		} else {
			sum.Success++
		}

		tB += result.Bytes
		tA += result.Attempts

		if result.Attempts > 1 {
			rT++
		}
	}
	sum.TotalBytes = tB
	sum.TotalAttempts = tA
	sum.RetriedTasks = rT
	return sum
}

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
	urlss := []string{
		"http://localhost:8080/slow",
		"http://localhost:8080/slow",
		"http://localhost:8080/slow",
		"http://localhost:8080/slow",
		"http://localhost:8080/slow",
		"http://localhost:8080/slow",
		"http://localhost:8080/slow",
		"http://localhost:8080/slow",
		"http://localhost:8080/slow",
		"http://localhost:8080/slow",
		"http://localhost:8080/slow",
		"http://localhost:8080/slow",
		"http://localhost:8080/slow",
		"http://localhost:8080/slow",
		"http://localhost:8080/slow",
		"http://localhost:8080/slow",
		"http://localhost:8080/slow",
		"http://localhost:8080/slow",
		"http://localhost:8080/slow",
		"http://localhost:8080/slow",
	}

	err := os.MkdirAll("downloads", 0o755)
	if err != nil {
		log.Println(err)
	}

	var choice int
	for {
		fmt.Println("请输入你要选择串行下载（1）还是并行下载（2）退出（3）或是测试(4)")
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			start := time.Now()
			ans := DownloadAllSerial(urls, "downloads")
			total := time.Since(start)
			printResults("串行", ans, total)
		case 2:
			start := time.Now()
			ans := DownloadAll(urls, 4, "downloads")
			total := time.Since(start)
			printResults("并行", ans, total)
		case 3:
			return
		case 4:
			start := time.Now()
			ans := DownloadAllSerial(urlss, "downloads")
			total := time.Since(start)
			printResults("串行", ans, total)

			start = time.Now()
			ans = DownloadAll(urlss, 1, "downloads")
			total = time.Since(start)
			printResults("一个并发", ans, total)

			start = time.Now()
			ans = DownloadAll(urlss, 4, "downloads")
			total = time.Since(start)
			printResults("四个并发", ans, total)

			start = time.Now()
			ans = DownloadAll(urlss, 8, "downloads")
			total = time.Since(start)
			printResults("八个并发", ans, total)
		}
	}
}

func printResults(title string, results []Result, total time.Duration) {
	fmt.Printf("=== %s ===\n", title)

	sumr := summarizeResults(results)

	for _, r := range results {
		if r.Err != nil {
			fmt.Printf("  [%d] %-42s 耗时=%8v  请求失败: %v  尝试次数: %v  保存路径: %v\n",
				r.Index, r.URL, r.Duration.Round(time.Millisecond), r.Err, r.Attempts, r.Path)
		} else {
			fmt.Printf("  [%d] %-42s %3d  %8dB  耗时=%8v   尝试次数：%v  保存路径: %v \n",
				r.Index, r.URL, r.StatusCode, r.Bytes, r.Duration.Round(time.Millisecond), r.Attempts, r.Path)
		}
	}

	fmt.Printf("成功 %d / 失败 %d，总字节 = %d，总耗时 = %v,总尝试次数 = %v， 重试任务数 = %v\n",
		sumr.Success, sumr.Failed, sumr.TotalBytes, total.Round(time.Millisecond), sumr.TotalAttempts, sumr.RetriedTasks)
}
