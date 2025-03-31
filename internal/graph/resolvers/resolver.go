package resolvers

import (
	"context"
	"time"

	"github.com/Colossus345/algo-train-backend/internal/models"
)

type Resolver struct {
	problems    []*models.Problem
	submissions map[string]*models.Submission
}

func NewResolver() *Resolver {
	// Initialize with some sample data
	problem1 := &models.Problem{
		ID:          "1",
		Title:       "Two Sum",
		Difficulty:  "Easy",
		Description: "Given an array of integers, return indices of the two numbers such that they add up to a specific target.",
		Examples: []models.Example{
			{
				Input:       "nums = [2,7,11,15], target = 9",
				Output:      "[0,1]",
				Explanation: "Because nums[0] + nums[1] == 9, we return [0, 1].",
			},
		},
		TestCases: []models.TestCase{
			{
				Input:    "[2,7,11,15]\n9",
				Output:   "[0,1]",
				IsHidden: false,
			},
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}


	return &Resolver{
		problems: []*models.Problem{
			problem1,
		},
		submissions: make(map[string]*models.Submission),
	}
}

// Add any additional resolver methods here if needed
