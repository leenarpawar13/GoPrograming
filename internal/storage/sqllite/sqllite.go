package sqllite

import (
	"database/sql"
	"fmt"

	config "github.com/leenarpawar13/students-api/internal"
	"github.com/leenarpawar13/students-api/internal/types"

	_ "modernc.org/sqlite"
)

type Sqllite struct {
	DB *sql.DB
}

func New(cfg *config.Config) (*Sqllite, error) {
	db, err := sql.Open("sqlite", cfg.StoragePath)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS students (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT,
		email TEXT,
        age INTEGER
	);`)
	if err != nil {
		return nil, err
	}

	return &Sqllite{DB: db}, nil
}

func (s *Sqllite) CreateStudent(name string, email string, age int) (int64, error) {

	stmt, err := s.DB.Prepare("INSERT INTO students(name, email, age) VALUES (?, ?, ?)")
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	result, err := stmt.Exec(name, email, age)
	if err != nil {
		return 0, err
	}

	lastID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return lastID, nil
}

func (s *Sqllite) GetStudentById(id int64) (types.Student, error) {

	stmt, err := s.DB.Prepare("SELECT id, name, email, age FROM students WHERE id = ? LIMIT 1")
	if err != nil {
		return types.Student{}, err
	}
	defer stmt.Close()

	var student types.Student

	err = stmt.QueryRow(id).Scan(
		&student.Id,
		&student.Name,
		&student.Email,
		&student.Age,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return types.Student{}, fmt.Errorf("no student found with id %d", id)
		}
		return types.Student{}, err
	}

	return student, nil
}

func (s *Sqllite) GetStudent() ([]types.Student, error) {

	rows, err := s.DB.Query("SELECT id, name, email, age FROM students")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []types.Student

	for rows.Next() {
		var st types.Student
		if err := rows.Scan(&st.Id, &st.Name, &st.Email, &st.Age); err != nil {
			return nil, err
		}
		students = append(students, st)
	}

	return students, nil
}
