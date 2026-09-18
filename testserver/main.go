package main

import (
	"fmt"
	"net/http"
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
	http.ListenAndServe(":8080", nil)

}

func fastHandler(w http.ResponseWriter, r *http.Request) {

	fmt.Fprintf(w, "<html><body>fast!<body></html>")

}

func slowHandler(w http.ResponseWriter, r *http.Request) {

	time.Sleep(200 * time.Millisecond)

	fmt.Fprintf(w, "<html><body>slow!</body></html>")
}

func errorHandler(w http.ResponseWriter, r *http.Request) {

	w.WriteHeader(500)

	fmt.Fprintf(w, "<html><body>error!</body></html>")
}

func bigHandler(w http.ResponseWriter, r *http.Request) {

	s := strings.Repeat("x", 100000)

	fmt.Fprintf(w, "<html><body>%s</body></html>", s)

}
