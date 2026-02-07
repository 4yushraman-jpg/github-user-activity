package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: github-activity <username>")
		return
	}
	username := os.Args[1]

	url := fmt.Sprintf("https://api.github.com/users/%s/events", username)

	resp, err := http.Get(url)
	if resp.StatusCode == 404 {
		fmt.Printf("Error: User '%s' not found.\n", username)
		return
	}
	if err != nil {
		fmt.Printf("Error fetching data: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Printf("Error: API returned status %d\n", resp.StatusCode)
		return
	}

	var events []GithubEvent

	err = json.NewDecoder(resp.Body).Decode(&events)
	if err != nil {
		fmt.Printf("Error decoding JSON: %v\n", err)
		return
	}

	fmt.Printf("Output:\n")
	for _, event := range events {
		switch event.Type {
		case "PushEvent":
			count := len(event.Payload.Commits)
			fmt.Printf("- Pushed %d commits to %s\n", count, event.Repo.Name)
		case "WatchEvent":
			fmt.Printf("- Starred %s\n", event.Repo.Name)
		case "CreateEvent":
			fmt.Printf("- Created repository %s\n", event.Repo.Name)
		case "IssuesEvent":
			fmt.Printf("- %s an issue in %s\n", event.Payload.Action, event.Repo.Name)
		default:
			fmt.Printf("- %s in %s\n", event.Type, event.Repo.Name)
		}
	}
}
