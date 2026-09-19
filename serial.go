package main

import (
	"io"
	"net/http"
	"time"
)

type Result struct {
	Index      int
	URL        string
	StatusCode int
	Bytes      int
	Err        error
	Duration   time.Duration
}

func fetchOne(url string) Result {

	start := time.Now()

	resp, err := http.Get(url)

	if err != nil {
		return Result{URL: url, Err: err, Duration: time.Since(start)}
	}

	defer resp.Body.Close()

	n, err := io.Copy(io.Discard, resp.Body)

	return Result{URL: url, StatusCode: resp.StatusCode, Bytes: int(n), Err: err, Duration: time.Since(start)}

}

func DownloadAllSerial(urls []string) []Result {

	results := make([]Result, 0, len(urls))

	for i, url := range urls {

		r := fetchOne(url)
		r.Index = i
		results = append(results, r)
	}

	return results
}
