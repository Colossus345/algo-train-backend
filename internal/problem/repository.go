package problem

import (
	"github.com/Colossus345/algo-train-backend/graph/model"
	"gorm.io/gorm"
)

type ProblemRepository interface {
	Problems(model.Pagination) ([]model.Problem, error)
	Problem(string) (model.Problem, error)
	Create(model.ProblemInput) (model.Problem, error)
	Update(model.ProblemInput) (model.Problem, error)
	Delete(string) (model.Status, error)
}
type rep struct {
	conn *gorm.DB
}

func NewRepository(conn *gorm.DB) ProblemRepository {
	return &rep{conn: conn}
}

func (r *rep) Problems(pag model.Pagination) ([]model.Problem, error) {
	panic("not implemented") // TODO: Implement
}

func (r *rep) Problem(id string) (model.Problem, error) {
	panic("not implemented") // TODO: Implement
}

func (r *rep) Create(problem model.ProblemInput) (model.Problem, error) {
	panic("not implemented") // TODO: Implement
}

func (r *rep) Update(problem model.ProblemInput) (model.Problem, error) {
	panic("not implemented") // TODO: Implement
}

func (r *rep) Delete(id string) (model.Status, error) {
	panic("not implemented") // TODO: Implement
}
