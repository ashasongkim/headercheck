package main

import (
	"context"
	"fmt"      //for printing
	"net/http" //talking to websites
	"os"       //operating system(args)
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	//for API call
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
	defer resp.Body.Close()
	//print code
	fmt.Println(resp.StatusCode)

	headers := []string{"Content-Security-Policy", "Strict-Transport-Security", "X-Content-Type-Options", "Referrer-Policy", "X-Frame-Options"}
	//goes through each header and asks for a response
	for _, h := range headers {
		value := resp.Header.Get(h)
		if value == "" {
			fmt.Println("missing", h)
		} else {
			fmt.Println("present", h, value)
		}
	}
	//connects to Claude, reads your key automatically
	ai := anthropic.NewClient()

	//send one message
	msg, err := ai.Messages.New(context.TODO(), anthropic.MessageNewParams{
		Model:     "claude-haiku-5-5",
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock("Say hello in one sentence.")),
		},
	})

	if err != nil {
		fmt.Println("error", err)
		os.Exit(1)
	}
	for _, block := range msg.Content { // 2. print reply
		if text, ok := block.AsAny().(anthropic.TextBlock); ok {
			fmt.Println(text.Text)
		}
	}

}
