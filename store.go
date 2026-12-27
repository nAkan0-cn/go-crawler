package main

import (
	"io"
	"log"
	"os"
)

// saveBody 把 body 里的内容存成 path 这个文件，返回写了多少字节。
// 中途出错时返回这个错误，不留下写了一半的文件，也不动以前存好的旧文件。
func saveBody(path string, body io.Reader) (int64, error) {

	f, err := os.Create(path + ".part")
	if err != nil {
		f.Close()
		err1 := os.Remove(path + ".part")
		if err1 != nil {
			log.Println(err1)
		}
		return 0, err
	}

	n, err := io.Copy(f, body)
	if err != nil {
		f.Close()
		err1 := os.Remove(path + ".part")
		if err1 != nil {
			log.Println(err1)
		}
		return n, err
	}

	err1 := f.Close()
	if err1 != nil {
		f.Close()
		err2 := os.Remove(path + ".part")
		if err2 != nil {
			log.Println(err2)
		}
		return n, err1
	}

	err2 := os.Rename(path+".part", path)
	if err2 != nil {
		err3 := os.Remove(path + ".part")
		if err3 != nil {
			log.Println(err3)
		}
		return n, err2
	}

	return n, nil
}
