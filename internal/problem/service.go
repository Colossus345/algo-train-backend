package problem

import "github.com/Colossus345/algo-train-backend/graph/model"

type ProblemService struct {
	rep ProblemRepository
	// queue !TODO

}

func NewProblemService(rep ProblemRepository) *ProblemService {
	return &ProblemService{rep}
}

func (r *ProblemService) Problems(pag model.Pagination) ([]model.Problem, error) {
	return r.rep.Problems(pag)
}

func (r *ProblemService) Problem(id string) (model.Problem, error) {
	return r.rep.Problem(id)
}

func (r *ProblemService) Create(problem model.ProblemInput) (*model.Problem, error) {
	return r.rep.Create(problem)
}

func (r *ProblemService) Update(problem model.ProblemInput) (*model.Problem, error) {
	return r.rep.Update(problem)
}

func (r *ProblemService) Delete(id string) (model.Status, error) {
	return r.rep.Delete(id)
}

func (r *ProblemService) TestTask(source model.SourceCode) (model.Status, error) {
	return model.Status{Status: true}, nil
}

func (r *ProblemService) SubmitTask(source model.SourceCode) (model.Status, error) {

	return model.Status{Status: true}, nil
}
