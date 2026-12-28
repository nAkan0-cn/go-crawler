package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestFetchOneWithContextSuccess 检查一次成功的下载。
// 目标：使用测试内临时 HTTP 服务，检查返回的 URL、状态码、字节数与错误。
func TestFetchOneWithContextSuccess(t *testing.T) {

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "hello")

	}) //处理请求的函数，代码实际执行在请求到来之后

	server := httptest.NewServer(handler) //创造并启动一个临时http服务，返回的对象保存在server变量中
	defer server.Close()                  //测试函数退出时关闭临时 HTTP 服务

	result := fetchOneWithContext(server.URL, "") //下载响应正文，返回 Result，保存在变量 result 中。

	if result.Err != nil {

		t.Fatalf("下载失败: %v", result.Err)
	} //输出错误信息、把测试标记为失败，并立即结束当前测试。

	if result.StatusCode != http.StatusOK {

		t.Errorf("下载失败，期望状态码: %v，实际状态码: %v", http.StatusOK, result.StatusCode)
	} //状态码不符合预期时，标记测试失败并继续检查

	if result.Bytes != 5 {

		t.Errorf("下载失败，期望下载字节：5, 实际下载字节: %v", result.Bytes)
	} //字节数不符合预期时，标记测试失败并继续检查

	if result.URL != server.URL {

		t.Errorf("下载失败，期望url: %v, 实际url: %v", server.URL, result.URL)
	} //URL 不符合预期时，标记测试失败并继续检查
}

// TestFetchOneWithContextTimeout 检查慢响应是否触发截止时间超时。
// 临时服务等待 2 秒；检查超时错误、URL、调用耗时和 Result.Duration。
// 400～1500ms 是测试容差，下载器本身的超时配置仍为 500ms。
// Server.Close 会等处理器结束，因此测试总耗时约 2 秒不等于下载调用耗时。
func TestFetchOneWithContextTimeout(t *testing.T) {

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		fmt.Fprint(w, "hello")
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	start := time.Now()
	result := fetchOneWithContext(server.URL, "")
	elapsed := time.Since(start)

	if elapsed > 1500*time.Millisecond || elapsed < 400*time.Millisecond {

		t.Errorf("下载调用耗时不符合预期，期望 400～1500ms，实际：%v", elapsed)
	}

	if !errors.Is(result.Err, context.DeadlineExceeded) {

		t.Errorf("期望截止时间超时错误，实际：%v", result.Err)
	}

	if result.URL != server.URL {

		t.Errorf("URL 不符合预期，期望：%v，实际：%v", server.URL, result.URL)
	}

	if result.Duration < 400*time.Millisecond || result.Duration > 1500*time.Millisecond {

		t.Errorf("Duration 不符合预期，期望 400～1500ms，实际：%v", result.Duration)
	}
}

// TestFetchOneWithContextHTTP500 检查 HTTP 500 响应的状态和正文记录。
// 服务立即返回 500 和 error（5 字节），检查 Err、StatusCode、Bytes 与 URL。
// 本例响应与正文正常接收，Err 应为 nil；状态码 500 是测试预期的数据。
func TestFetchOneWithContextHTTP500(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "error")
	})

	server := httptest.NewServer(handler)
	defer server.Close()
	result := fetchOneWithContext(server.URL, "")

	if result.Err != nil {

		t.Errorf("期望正常接收 HTTP 500 响应，实际错误：%v", result.Err)
	}

	if result.StatusCode != http.StatusInternalServerError {

		t.Errorf("状态码不符合预期，期望：%v，实际：%v", http.StatusInternalServerError, result.StatusCode)
	}

	if result.Bytes != 5 {

		t.Errorf("字节数不符合预期，期望：5，实际：%v", result.Bytes)
	}

	if result.URL != server.URL {

		t.Errorf("URL 不符合预期，期望：%v，实际：%v", server.URL, result.URL)
	}
}

// TestFetchOneWithContextInvalidURL 检查非法地址会返回错误并保留原 URL。
// 直接传入 ://bad，无需启动临时 HTTP 服务。
func TestFetchOneWithContextInvalidURL(t *testing.T) {

	result := fetchOneWithContext("://bad", "")

	if result.Err == nil {
		t.Errorf("期望非法 URL 返回错误，实际 Err：%v", result.Err)
	}

	if result.URL != "://bad" {
		t.Errorf("URL 不符合预期，期望：://bad，实际：%v", result.URL)
	}
}

// TestFetchOneWithContextHTTPResponse 以表驱动方式检查三类 HTTP 响应。
// 用例：200 + hello（5 字节）、500 + error（5 字节）、200 + 空正文（0 字节）。
// 每行保存服务输入与预期结果，range 遍历后用 t.Run 建立命名子测试。
// 每个子测试创建并关闭自己的临时服务，共用 Err、状态码、字节数和 URL 检查。
// 三组响应均可正常接收，Err 应为 nil；500 是本组期望的状态码。
func TestFetchOneWithContextHTTPResponse(t *testing.T) {

	type httpResponsecase struct {
		name           string
		statusCode     int
		body           string
		wantStatusCode int
		wantBytes      int
	}

	cases := []httpResponsecase{
		{name: "success", statusCode: http.StatusOK, body: "hello", wantStatusCode: http.StatusOK, wantBytes: 5},
		{name: "http500", statusCode: http.StatusInternalServerError, body: "error", wantStatusCode: http.StatusInternalServerError, wantBytes: 5},
		{name: "empty_body", statusCode: http.StatusOK, body: "", wantStatusCode: http.StatusOK, wantBytes: 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

				w.WriteHeader(tc.statusCode)
				fmt.Fprint(w, tc.body)
			})

			server := httptest.NewServer(handler)
			defer server.Close()
			result := fetchOneWithContext(server.URL, "")

			if result.Err != nil {
				t.Fatalf("下载失败: %v", result.Err)
			}

			if result.StatusCode != tc.wantStatusCode {
				t.Errorf("状态码不符合预期，期望：%v，实际：%v", tc.wantStatusCode, result.StatusCode)
			}

			if result.Bytes != tc.wantBytes {
				t.Errorf("字节数不符合预期，期望：%v，实际：%v", tc.wantBytes, result.Bytes)
			}

			if result.URL != server.URL {
				t.Errorf("URL 不符合预期，期望：%v，实际：%v", server.URL, result.URL)
			}
		})
	}

	t.Logf("用例数量：%v", len(cases))
}
