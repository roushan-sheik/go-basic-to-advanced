package main

import (
	"fmt"
	"net/http"
	"time"
)

type  Result struct{
	Url string
	Status string
	Error error
} 

func checkUrl (url string, ch chan Result){
	res, err :=http.Get(url)

	if err != nil{
	   ch  <- Result{
		Url: url,
		Status: "is down",
		Error: err,
	   }
	   return
	} 
	   
	ch <- Result{
		Url: url,
		Status: "is up",
		Error: nil,
	   }
	  defer res.Body.Close()
 
}

func main() {
	urls := []string{
		"http://www.golang.org",
		"http://www.google.com",
		"http://www.github.com",
		"http://www.medium.com",
		"http://www.stackoverflow.com,",
		"http://www.yahoo.com",
		"http://www.bing.com",
	}
start := time.Now()

ch := make(chan Result)



 for _ , url := range urls {
	go checkUrl(url, ch)

 }

 for range urls{
	result:= <- ch

	if result.Error != nil {
		fmt.Println("Url:", result.Url, "Status:", result.Status, "Error:", result.Error)
		continue
	}

	fmt.Println("Result", result)
 }

 fmt.Println("time taken :", time.Since(start))

 fmt.Println("All check successfully")


}