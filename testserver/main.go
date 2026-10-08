package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func main() {
	http.HandleFunc("/fast", fastHandler)
	http.HandleFunc("/slow", slowHandler)
	http.HandleFunc("/error", errorHandler)
	http.HandleFunc("/big", bigHandler)

	fmt.Println("测试服务器启动: http://localhost:8080/fast")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("服务器启动失败", err)
	}
}

func fastHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "<html><body>fast!</body></html>")
}

func slowHandler(w http.ResponseWriter, r *http.Request) {
	// 查询参数不属于路由路径；/slow?ms=2000 仍由这个 handler 处理。
	msText := r.URL.Query().Get("ms")
	ms, err := strconv.Atoi(msText)
	if err != nil || ms < 0 {
		ms = 200
	}

	// 单位必须是毫秒（Millisecond），不是微秒（Microsecond）。
	// Sleep 本身不会监听客户端取消；这里保留它来模拟慢响应。
	time.Sleep(time.Duration(ms) * time.Millisecond)
	fmt.Fprintf(w, "<html><body>slow ms参数 = %dms\n!</body></html>", ms)
}

func errorHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusInternalServerError)
	fmt.Fprintf(w, "<html><body>error!</body></html>")
}

func bigHandler(w http.ResponseWriter, r *http.Request) {
	s := strings.Repeat("x", 100000)
	fmt.Fprintf(w, "<html><body>%s</body></html>", s)
}
