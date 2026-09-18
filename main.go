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
		"http://localhost:8080/slow",
		"http://localhost:8080/error",
		"http://localhost:8080/big",
	}

	start := time.Now()
	ans := DownloadAllSerial(urls)
	total := time.Since(start)

	fmt.Println("串行下载")
	for _, v := range ans {
		if v.Err != nil {
			fmt.Printf("%-40s 请求失败:%v\n", v.URL, v.Err)
			continue
		}
		fmt.Printf("  %-40s %3d  %8dB  %6v\n", v.URL, v.StatusCode, v.Bytes, v.Duration.Round(time.Millisecond))
	}

	ok, fail, totalBytes := 0, 0, 0
	for _, r := range ans {
		if r.Err != nil || r.StatusCode >= 400 {
			fail++
		} else {
			ok++
		}
		totalBytes += r.Bytes
	}
	fmt.Printf("成功 %d / 失败 %d，总字节 = %d，总耗时 = %v\n", ok, fail, totalBytes, total.Round(time.Millisecond))
}
