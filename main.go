package main

import (
	"fmt" //for printing
	"os" //operating system(args)
)

func main() {
	//fails if count is wrong
	//prints url otherwise
	if len(os.Args) != 2{
		fmt.Println("usage: headercheck <url>")
		os.Exit(1)
	}
	url := os.Args[1]
	fmt.Println(url)
}