package main

import (
	"bufio"
	"errors"
	"io"
	"io/fs"
	"log"
	"os"
)

func main() {
	f, err := os.OpenFile("bufio-test.txt", os.O_RDWR|os.O_APPEND|os.O_CREATE, fs.ModePerm)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	// 写入内容
	writer := bufio.NewWriterSize(f, 8096)
	str := "我是程序员Query"
	if _, err := writer.WriteString(str); err != nil {
		panic(err)
	}
	if err := writer.Flush(); err != nil {
		panic(err)
	}

	// 关键：读取前把文件指针移回开头
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		panic(err)
	}

	// 读取内容
	reader := bufio.NewReaderSize(f, 8096)
	content := make([]byte, 1024)
	n, err3 := reader.Read(content)
	if err3 != nil && !errors.Is(err3, io.EOF) {
		panic(err3)
	}

	log.Printf("内容为: %s", content[0:n])
}
