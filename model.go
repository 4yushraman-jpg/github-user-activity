package main

import "time"

type Commit struct {
	Message string `json:"message"`
}

type Payload struct {
	Commits []Commit `json:"commits"`
	Action  string   `json:"action"`
}

type Repo struct {
	Name string `json:"name"`
}

type GithubEvent struct {
	Type      string    `json:"type"`
	Repo      Repo      `json:"repo"`
	Payload   Payload   `json:"payload"`
	CreatedAt time.Time `json:"created_at"`
}
