package problem_model

import "github.com/Colossus345/algo-train-backend/graph/model"

type Problem struct {
	ID          *string     `json:"ID,omitempty" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name        string      `json:"Name"`
	Description string      `json:"Description"`
	Difficulty  string      `json:"Difficulty"`
	TestCases   []*TestCase `json:"TestCases,omitempty" gorm:"foreignKey:ProblemId"`
}
type TestCase struct {
	ID        string
	ProblemId string ``
	Input     string `gorm:"type:varchar"`
	Output    string `gorm:"type:varchar"`
}

func (p *Problem) ToModel() *model.Problem {
	out := &model.Problem{}

	out.ID = p.ID
	out.Description = p.Description
	out.Name = p.Name
	out.Difficulty = model.Difficulty(p.Difficulty)
	return out
}

func (p *Problem) FromModel(in *model.ProblemInput) {
	if p == nil {
		return
	}
	p.ID = in.ID
	p.Description = in.Description
	p.Name = in.Name
	p.Difficulty = in.Difficulty.String()
	// p.TestCases = in.TestCases
}
