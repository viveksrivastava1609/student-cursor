package repository

import (
	"errors"
	"sort"
	"sync"

	"school-system/backend/internal/models"
)

// ClassSummary provides aggregate metrics per class.
type ClassSummary struct {
	ClassName       string  `json:"className"`
	StudentCount    int     `json:"studentCount"`
	ClassAverage    float64 `json:"classAverage"`
	TopStudentName  string  `json:"topStudentName"`
	TopStudentScore float64 `json:"topStudentScore"`
}

// StudentRepository keeps students in memory with concurrency safety.
type StudentRepository struct {
	mu       sync.RWMutex
	nextID   int64
	students map[int64]models.Student
}

// NewStudentRepository creates an in-memory repository with sample data.
func NewStudentRepository() *StudentRepository {
	r := &StudentRepository{
		nextID:   1,
		students: make(map[int64]models.Student),
	}

	seed := []models.Student{
		{FirstName: "Aarav", LastName: "Sharma", Email: "aarav@example.com", Phone: "555-0101", ClassName: "Class 8A", DateOfBirth: "2012-03-11", Address: "12 Palm Street", Marks: []models.SubjectMark{{Subject: "Math", Score: 86}, {Subject: "Science", Score: 89}, {Subject: "English", Score: 82}}},
		{FirstName: "Diya", LastName: "Patel", Email: "diya@example.com", Phone: "555-0102", ClassName: "Class 8A", DateOfBirth: "2012-06-22", Address: "47 Lake View", Marks: []models.SubjectMark{{Subject: "Math", Score: 92}, {Subject: "Science", Score: 90}, {Subject: "English", Score: 94}}},
		{FirstName: "Rohan", LastName: "Nair", Email: "rohan@example.com", Phone: "555-0103", ClassName: "Class 9B", DateOfBirth: "2011-11-04", Address: "7 Hill Park", Marks: []models.SubjectMark{{Subject: "Math", Score: 78}, {Subject: "Science", Score: 84}, {Subject: "English", Score: 80}}},
	}

	for _, s := range seed {
		_, _ = r.Create(s)
	}

	return r
}

// List returns all students sorted by ID.
func (r *StudentRepository) List() []models.Student {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]models.Student, 0, len(r.students))
	for _, s := range r.students {
		items = append(items, s)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].ID < items[j].ID
	})
	return items
}

// Create inserts a new student and assigns an ID.
func (r *StudentRepository) Create(student models.Student) (models.Student, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	student.ID = r.nextID
	r.nextID++
	r.students[student.ID] = student
	return student, nil
}

// Update replaces an existing student by ID.
func (r *StudentRepository) Update(id int64, student models.Student) (models.Student, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.students[id]; !ok {
		return models.Student{}, errors.New("student not found")
	}
	student.ID = id
	r.students[id] = student
	return student, nil
}

// Delete removes a student by ID.
func (r *StudentRepository) Delete(id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.students[id]; !ok {
		return errors.New("student not found")
	}
	delete(r.students, id)
	return nil
}

// ClassWiseSummary calculates class-wise averages and top performers.
func (r *StudentRepository) ClassWiseSummary() []ClassSummary {
	r.mu.RLock()
	defer r.mu.RUnlock()

	group := map[string][]models.Student{}
	for _, s := range r.students {
		group[s.ClassName] = append(group[s.ClassName], s)
	}

	result := make([]ClassSummary, 0, len(group))
	for className, students := range group {
		totalAverage := 0.0
		topScore := -1.0
		topName := ""

		for _, s := range students {
			avg := s.Average()
			totalAverage += avg
			if avg > topScore {
				topScore = avg
				topName = s.FirstName + " " + s.LastName
			}
		}

		result = append(result, ClassSummary{
			ClassName:       className,
			StudentCount:    len(students),
			ClassAverage:    totalAverage / float64(len(students)),
			TopStudentName:  topName,
			TopStudentScore: topScore,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ClassName < result[j].ClassName
	})
	return result
}
