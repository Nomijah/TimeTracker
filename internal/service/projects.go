// Package service holds the Wails services the frontend calls through the
// generated bindings. Services own all validation; the database CHECK
// constraints are a second line of defence.
package service

import (
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// DefaultColor is used when a project is created without a color.
const DefaultColor = "#4f7cff"

const maxNameLen = 80

var colorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// Project is a thing hours are logged against.
type Project struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Color    string `json:"color"`
	Archived bool   `json:"archived"`
}

// ProjectService manages projects. Projects are archived, never deleted, so
// old entries keep their project.
type ProjectService struct {
	db *sql.DB
}

// NewProjectService returns a ProjectService backed by db.
func NewProjectService(db *sql.DB) *ProjectService {
	return &ProjectService{db: db}
}

// List returns projects ordered by name. Archived ones are included only
// when includeArchived is true.
func (s *ProjectService) List(includeArchived bool) ([]Project, error) {
	q := "SELECT id, name, color, archived FROM projects"
	if !includeArchived {
		q += " WHERE archived = 0"
	}
	q += " ORDER BY name COLLATE NOCASE, id"
	rows, err := s.db.Query(q)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []Project{}
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Color, &p.Archived); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Create adds a project. An empty color means DefaultColor.
func (s *ProjectService) Create(name, color string) (Project, error) {
	name, err := cleanName(name)
	if err != nil {
		return Project{}, err
	}
	if color == "" {
		color = DefaultColor
	}
	if err := checkColor(color); err != nil {
		return Project{}, err
	}
	res, err := s.db.Exec("INSERT INTO projects (name, color) VALUES (?, ?)", name, color)
	if err != nil {
		return Project{}, nameError(err, name)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Project{}, err
	}
	return s.get(id)
}

// Rename changes a project's name.
func (s *ProjectService) Rename(id int64, name string) (Project, error) {
	name, err := cleanName(name)
	if err != nil {
		return Project{}, err
	}
	res, err := s.db.Exec("UPDATE projects SET name = ? WHERE id = ?", name, id)
	if err != nil {
		return Project{}, nameError(err, name)
	}
	return s.afterUpdate(res, id)
}

// SetColor changes a project's color (#rrggbb).
func (s *ProjectService) SetColor(id int64, color string) (Project, error) {
	if err := checkColor(color); err != nil {
		return Project{}, err
	}
	res, err := s.db.Exec("UPDATE projects SET color = ? WHERE id = ?", color, id)
	if err != nil {
		return Project{}, err
	}
	return s.afterUpdate(res, id)
}

// SetArchived archives or restores a project.
func (s *ProjectService) SetArchived(id int64, archived bool) (Project, error) {
	res, err := s.db.Exec("UPDATE projects SET archived = ? WHERE id = ?", archived, id)
	if err != nil {
		return Project{}, err
	}
	return s.afterUpdate(res, id)
}

func (s *ProjectService) afterUpdate(res sql.Result, id int64) (Project, error) {
	if n, err := res.RowsAffected(); err != nil {
		return Project{}, err
	} else if n == 0 {
		return Project{}, errNotFound("project")
	}
	return s.get(id)
}

func (s *ProjectService) get(id int64) (Project, error) {
	var p Project
	err := s.db.QueryRow("SELECT id, name, color, archived FROM projects WHERE id = ?", id).
		Scan(&p.ID, &p.Name, &p.Color, &p.Archived)
	if errors.Is(err, sql.ErrNoRows) {
		return Project{}, errNotFound("project")
	}
	return p, err
}

func cleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		return "", errors.New("project name can't be empty")
	case utf8.RuneCountInString(name) > maxNameLen:
		return "", fmt.Errorf("project name can be at most %d characters", maxNameLen)
	}
	return name, nil
}

func checkColor(color string) error {
	if !colorRe.MatchString(color) {
		return fmt.Errorf("%q is not a color like #4f7cff", color)
	}
	return nil
}

func nameError(err error, name string) error {
	if strings.Contains(err.Error(), "UNIQUE constraint failed") {
		return fmt.Errorf("a project named %q already exists", name)
	}
	return err
}

func errNotFound(what string) error {
	return fmt.Errorf("%s not found", what)
}
