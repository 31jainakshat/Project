package storage

import "github.com/31jainakshat/studentsApi/internal/types"

type Storage interface {
	CreateStudent(name string, email string, age int) (int64, error)
	RetrieveStudentById(id int64) (types.Student, error)
	GetStudentList() ([]types.Student, error)
	DeleteStudent(id int64) error
	UpdateStudent(id int64, name string, email string, age int) (int64, error)
}
