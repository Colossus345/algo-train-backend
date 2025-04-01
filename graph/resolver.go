package graph

import "github.com/Colossus345/algo-train-backend/internal/problem"

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct {
	Ps *problem.ProblemService
}

func defaultResolver() *Resolver {
	return &Resolver{}
}

type WithFunc func(*Resolver)


func NewResolver(opts ...WithFunc) *Resolver {

	res := defaultResolver()

	for _, opt := range opts {
		opt(res)
	}

	return res

}
