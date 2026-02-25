package services

import (
	"errors"

	"example.com/student-api/models"
	"example.com/student-api/repositories"
)

type StudentService struct {
	Repo *repositories.StudentRepository
}

func (s *StudentService) GetStudents() ([]models.Student, error) {
	return s.Repo.GetAll()
}

func (s *StudentService) GetStudentByID(id string) (*models.Student, error) {
	return s.Repo.GetByID(id)
}

func (s *StudentService) CreateStudent(student models.Student) error {

	// ✅ Validation ตัวอย่าง
	if student.Name == "" {
		return errors.New("name is required")
	}

	if student.GPA < 0 || student.GPA > 4 {
		return errors.New("GPA must be between 0 and 4")
	}

	return s.Repo.Create(student)
}

// ==========================
// UPDATE
// ==========================

func (s *StudentService) UpdateStudent(id string, student models.Student) (*models.Student, error) {

	// เช็คว่ามี student นี้ไหม
	existing, err := s.Repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, errors.New("student not found")
	}

	// ✅ Validation
	if student.Name == "" {
		return nil, errors.New("name is required")
	}

	if student.GPA < 0 || student.GPA > 4 {
		return nil, errors.New("GPA must be between 0 and 4")
	}

	err = s.Repo.Update(id, student)
	if err != nil {
		return nil, err
	}

	// ดึงข้อมูลล่าสุดกลับมา
	return s.Repo.GetByID(id)
}

// ==========================
// DELETE
// ==========================

func (s *StudentService) DeleteStudent(id string) error {

	existing, err := s.Repo.GetByID(id)
	if err != nil {
		return err
	}
	if existing == nil {
		return errors.New("student not found")
	}

	return s.Repo.Delete(id)
}
