package main

import (
	"fmt"      //for printing
	"net/http" //talking to websites
	"os"       //operating system(args)
	"time"
)

func main() {
	//fails if count is wrong
	//prints url otherwise
	if len(os.Args) != 2 {
		fmt.Println("usage: headercheck <url>")
		os.Exit(1)
	}
	url := os.Args[1]
	fmt.Println(url)

	//http.Client: ready made type from GO
	client := &http.Client{Timeout: 10 * time.Second}

	//send a request
	//receive(resp): (resp: website ans, err: error)
	resp, err := client.Get(url)
	if err != nil {
		fmt.Println("error: ", err)
		os.Exit(1)
	}
	//close when function ends
	//close when function ends
	defer resp.Body.Close()
	fmt.Println(resp.StatusCode)
}
