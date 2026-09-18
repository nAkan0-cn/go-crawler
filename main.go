package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {

	http.HandleFunc("/fast", fastHandler)

	fmt.Println("测试服务器启动: http://localhost:8080/fast")
	http.ListenAndServe(":8080", nil)

}

func fastHandler(w http.ResponseWriter, r *http.Request) {

	fmt.Fprintf(w, "<html><body>fast!<body></html>")

}

func slowHandler(w http.ResponseWriter, r *http.Request) {

	time.Sleep(200 * time.Millisecond)

	fmt.Fprintf(w, "<html><body>slow!<body></html>")
}

func Error(err error) {

}

func big(sTr string) {

}
