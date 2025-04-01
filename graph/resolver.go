package graph

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct{

}


func defaultResolver() *Resolver {
	return &Resolver{}
}

type WithFunc func(*Resolver)

func NewResolver(opts ...WithFunc) *Resolver {

	res := defaultResolver()

	return res

}
