package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan string)

	go uploadFile(ch)

	fileURL := <-ch

	fmt.Println("File url is:", fileURL)
}

func uploadFile(ch chan string) {
	fmt.Println("Uploading file to s3 bucket")
	time.Sleep(3 * time.Second)

	fmt.Println("File uploaded to s3 Done")

	fileURL := "https://file/photo.com.jpg"

	ch <- fileURL
}