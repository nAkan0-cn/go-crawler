package main

// 辅助测试（AI 编写，不要改）：第 2 步，把 saveBody 接进下载流程。
// 运行：go test -v -count=1 -timeout 60s -run TestStore

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestStoreOne(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/error" {
			w.WriteHeader(http.StatusInternalServerError)
		}
		fmt.Fprint(w, "hello")
	}))
	defer server.Close()

	dir := t.TempDir()
	path := filepath.Join(dir, "a.html")
	r := fetchOneWithContext(server.URL+"/ok", path)
	if r.Err != nil || r.Bytes != 5 || r.Path != path {
		t.Errorf("成功时：Err=%v Bytes=%d Path=%q，应该是 nil、5、%q", r.Err, r.Bytes, r.Path, path)
	}
	fileIs(t, path, "hello")

	r = fetchOneWithContext(server.URL+"/error", filepath.Join(dir, "b.html"))
	if r.StatusCode != 500 || r.Bytes != 5 || r.Path != "" {
		t.Errorf("500 时：状态码=%d Bytes=%d Path=%q，应该是 500、5、空", r.StatusCode, r.Bytes, r.Path)
	}

	r = fetchOneWithContext(server.URL+"/ok", "")
	if r.Err != nil || r.Bytes != 5 || r.Path != "" {
		t.Errorf("path 为空时：Err=%v Bytes=%d Path=%q，应该是 nil、5、空", r.Err, r.Bytes, r.Path)
	}
	onlyFiles(t, dir, "a.html")
}

// 正文发到一半卡住，每次都超时：重试用完，不留半个文件。
func TestStoreTimeoutLeavesNothing(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		fmt.Fprint(w, "half")
		w.(http.Flusher).Flush()
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
		}
	}))
	defer server.Close()

	dir := t.TempDir()
	r := fetchOneWithRetry(server.URL, filepath.Join(dir, "a.html"), 1, 0)
	if r.Err == nil || r.Path != "" {
		t.Errorf("Err=%v Path=%q，应该有错误、Path 为空", r.Err, r.Path)
	}
	if calls.Load() != 2 {
		t.Errorf("请求了 %d 次，应该是 2 次（超时要重试）", calls.Load())
	}
	onlyFiles(t, dir)
}

// 第一次发到一半卡住，第二次正常：文件里是第二次的完整内容。
func TestStoreRetryThenOK(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			fmt.Fprint(w, "first-half-first-half")
			w.(http.Flusher).Flush()
			select {
			case <-r.Context().Done():
			case <-time.After(3 * time.Second):
			}
			return
		}
		fmt.Fprint(w, "second")
	}))
	defer server.Close()

	dir := t.TempDir()
	path := filepath.Join(dir, "a.html")
	r := fetchOneWithRetry(server.URL, path, 2, 0)
	if r.Err != nil || r.Attempts != 2 || r.Path != path {
		t.Errorf("Err=%v Attempts=%d Path=%q，应该是 nil、2、%q", r.Err, r.Attempts, r.Path, path)
	}
	fileIs(t, path, "second")
	onlyFiles(t, dir, "a.html")
}

// 三条地址的最后一段都是 page，还带参数：各存各的，内容和 Index 对得上。
func TestStoreAll(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("n") == "2" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		fmt.Fprint(w, strings.Repeat("内容"+r.URL.Query().Get("n"), 2000))
	}))
	defer server.Close()

	var urls []string
	for i := 0; i < 8; i++ {
		urls = append(urls, fmt.Sprintf("%s/page?n=%d", server.URL, i))
	}
	runs := map[string]func(dir string) []Result{
		"串行":       func(dir string) []Result { return DownloadAllSerial(urls, dir) },
		"4个worker": func(dir string) []Result { return DownloadAll(urls, 4, dir) },
	}
	for name, run := range runs {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			var want []string
			results := run(dir)
			if len(results) != len(urls) {
				t.Fatalf("给了 %d 个网址，只返回 %d 条结果", len(urls), len(results))
			}
			for i, r := range results {
				if i == 2 { // 404 不存
					if r.Path != "" {
						t.Errorf("404 的 Path=%q，应该是空", r.Path)
					}
					continue
				}
				file := fmt.Sprintf("%03d.html", i)
				want = append(want, file)
				if r.Path != filepath.Join(dir, file) {
					t.Errorf("第 %d 条的 Path=%q，应该以 %s 结尾", i, r.Path, file)
				}
				fileIs(t, filepath.Join(dir, file), strings.Repeat(fmt.Sprintf("内容%d", i), 2000))
			}
			onlyFiles(t, dir, want...)
		})
	}
}
