package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

type NtfyJSON struct {
	Event   string `json:"event"`
	Message string `json:"message"`
}

func main() {
	InputURL := "https://ntfy.sh/shell-over-ntfy-input"
	OutputURL := "https://ntfy.sh/shell-over-ntfy-output/json"
	outputRecieved := make(chan bool)

	go printOutput(OutputURL, outputRecieved)

	inputScanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Printf("shell> ")
		if inputScanner.Scan() {
			userInput := strings.TrimSpace(inputScanner.Text())
			if userInput == "" {
				continue
			}
			resp, err := http.Post(InputURL, "text/plain", strings.NewReader(userInput))
			if err != nil {
				fmt.Printf("\n[Error Posting command: %v]\n", err)
				continue
			}
			resp.Body.Close()
			<-outputRecieved
		}
		if err := inputScanner.Err(); err != nil && err != io.EOF {
			fmt.Printf("\n[Stream Error: %v]\n", err)
		}
	}
}

func printOutput(url string, done chan bool) {
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Failed to connect to output stram: %v\n", err)
		return
	}
	defer resp.Body.Close()

	outputScanner := bufio.NewScanner(resp.Body)
	for outputScanner.Scan() {
		var ntfyJSON NtfyJSON

		if err := json.Unmarshal(outputScanner.Bytes(), &ntfyJSON); err != nil {
			continue
		}

		if ntfyJSON.Event == "message" {
			if ntfyJSON.Message == "ENDOFOUTPUT" {
				done <- true
				continue
			}
			fmt.Println(ntfyJSON.Message)
		}
	}

	if err := outputScanner.Err(); err != nil && err != io.EOF {
		fmt.Printf("\n[Stream Error: %v]\n", err)
	}
}
