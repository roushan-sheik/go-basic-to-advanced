package main

import (
	"fmt"
	"sync"
	"time"
)

var wg  sync.WaitGroup

func main(){

	start := time.Now()

	// go uploadFile()
	// go saveToDB()
	// go sentEmail()

	// wg.Add(1)
	// uploadFile()

	// wg.Add(1)
	// saveToDB()

	// wg.Add(1)
	// sentEmail()
	
	// wg.Go(uploadFile)
	// wg.Go(saveToDB)
	// wg.Go(sentEmail)



// wg.Wait()
fmt.Println("All task completed")
fmt.Println("Time taken:", time.Since(start))

}

func uploadFile (){

	// defer wg.Done()

	fmt.Println("Uploading file to s3 buket")
	time.Sleep(3* time.Second)
	fmt.Println("File uploaded to s3 Done")
	
}

func saveToDB (){
	// defer wg.Done()

	fmt.Println("Saving to DB...")
	time.Sleep(2 * time.Second)
	fmt.Println("Saved to DB")
}


func sentEmail(){
	// wg.Done()

	fmt.Println("Sending email...")
	time.Sleep(4 * time.Second)
	fmt.Println("Email sent")
}