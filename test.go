package main

import (
	"bufio"
	"fmt"
	"net/http"
)

func main() {
	topic := "mytopic" // Change this to your topic
	url := fmt.Sprintf("https://ntfy.sh/%s/raw", topic)

	resp, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	fmt.Printf("Subscribed to %s... Listening for messages\n", topic)

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		// Each line is a JSON object representing a notification
		fmt.Println("Received:", scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Error reading stream: %v\n", err)
	}
}
