package models

import "time"

type Submission struct {
	ID           string    `json:"id"`
	ProblemID    string    `json:"problemId"`
	Code         string    `json:"code"`
	Language     string    `json:"language"`
	Status       string    `json:"status"`
	Result       string    `json:"result,omitempty"`
	Error        string    `json:"error,omitempty"`
	ExecutionTime int       `json:"executionTime,omitempty"`
	MemoryUsage   int       `json:"memoryUsage,omitempty"`
	CreatedAt    time.Time `json:"createdAt"`
}

type SubmissionEvent struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"` // "test" or "submit"
	ProblemID string    `json:"problemId"`
	Code      string    `json:"code"`
	Language  string    `json:"language"`
	CreatedAt time.Time `json:"createdAt"`
}
