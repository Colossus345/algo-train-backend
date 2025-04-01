package problem

import (
	"github.com/Colossus345/algo-train-backend/graph/model"
	problem_model "github.com/Colossus345/algo-train-backend/internal/problem/model"
	"gorm.io/gorm"
)

type ProblemRepository interface {
	Problems(model.Pagination) ([]model.Problem, error)
	Problem(string) (model.Problem, error)
	Create(model.ProblemInput) (*model.Problem, error)
	Update(model.ProblemInput) (*model.Problem, error)
	Delete(string) (model.Status, error)
}

type rep struct {
	conn *gorm.DB
}

func NewRepository(conn *gorm.DB) ProblemRepository {
	return &rep{conn: conn}
}

func (r *rep) Problems(pag model.Pagination) ([]model.Problem, error) {
	result := []problem_model.Problem{}

	res := r.conn.Limit(int(*pag.Take)).Offset(int(*pag.Take)).Find(&result)

	exter := []model.Problem{}
	for _, el := range result {
		exter = append(exter, *el.ToModel())
	}

	return exter, res.Error
}

func (r *rep) Problem(id string) (model.Problem, error) {
	result := model.Problem{}
	res := r.conn.Find(&result, id)
	return result, res.Error
}

func (r *rep) Create(problem model.ProblemInput) (*model.Problem, error) {
	result := problem.ToModel()
	res := r.conn.Create(&result)
	return result, res.Error
}

func (r *rep) Update(problem model.ProblemInput) (*model.Problem, error) {
	result := problem.ToModel()
	res := r.conn.Save(&result)
	return result, res.Error
}

func (r *rep) Delete(id string) (model.Status, error) {
	result := r.conn.Delete(&model.Problem{}, id)
	if result.Error != nil {
		return model.Status{Status: false}, nil
	}
	return model.Status{Status: true}, nil
}
