package models

// SubjectMark represents the marks scored by a student in one subject.
type SubjectMark struct {
	Subject string  `json:"subject"`
	Score   float64 `json:"score"`
}

// Student stores personal information and all subject marks.
type Student struct {
	ID         int64         `json:"id"`
	FirstName  string        `json:"firstName"`
	LastName   string        `json:"lastName"`
	Email      string        `json:"email"`
	Phone      string        `json:"phone"`
	ClassName  string        `json:"className"`
	DateOfBirth string       `json:"dateOfBirth"`
	Address    string        `json:"address"`
	Marks      []SubjectMark `json:"marks"`
}

// Average returns the average score across all subjects.
func (s Student) Average() float64 {
	if len(s.Marks) == 0 {
		return 0
	}

	total := 0.0
	for _, mark := range s.Marks {
		total += mark.Score
	}

	return total / float64(len(s.Marks))
}
