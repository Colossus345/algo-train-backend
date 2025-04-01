package model

func (in *ProblemInput) ToModel() *Problem {
	if in == nil {
		return nil
	}
	tests := []*TestCase{}
	for _, t := range in.TestCases {
		tests = append(tests, t.ToModel())
	}
	return &Problem{
		ID:          in.ID,
		Description: in.Description,
		Name:        in.Name,
		Difficulty:  in.Difficulty,
		TestCases:   tests,
	}
}

func (in *TestCaseInput) ToModel() *TestCase {
	return &TestCase{Output: in.Output, Input: in.Input}
}
