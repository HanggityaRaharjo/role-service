package service

import (
	"errors"
	"regexp"
	"role-service/internal/model"
	"role-service/internal/repository"
	"strings"

	"gorm.io/gorm"
)

type CreateRoleInput struct {
	Code        string  `json:"code" binding:"required,min=2,max=50"`
	Name        string  `json:"name" binding:"required,min=2,max=100"`
	Description *string `json:"description"`
	IsSystem    bool    `json:"is_system"`
	IsActive    *bool   `json:"is_active"`
}

type UpdateRoleInput struct {
	Name        string  `json:"name" binding:"required,min=2,max=100"`
	Description *string `json:"description"`
	IsActive    *bool   `json:"is_active"`
}

type RoleService interface {
	GetAllRoles(activeOnly bool) ([]model.Role, error)
	GetRoleByID(id string) (*model.Role, error)
	GetRoleByCode(code string) (*model.Role, error)
	CreateRole(input CreateRoleInput) (*model.Role, error)
	UpdateRole(id string, input UpdateRoleInput) (*model.Role, error)
	DeleteRole(id string) error
	SeedDefaultRoles() error
}

type roleService struct {
	repo repository.RoleRepository
}

func NewRoleService(repo repository.RoleRepository) RoleService {
	return &roleService{repo: repo}
}

var codeRegex = regexp.MustCompile(`^[a-z0-9_]+$`)

func normalizeCode(raw string) string {
	cleaned := strings.TrimSpace(strings.ToLower(raw))
	cleaned = strings.ReplaceAll(cleaned, " ", "_")
	cleaned = strings.ReplaceAll(cleaned, "-", "_")
	return cleaned
}

func (s *roleService) GetAllRoles(activeOnly bool) ([]model.Role, error) {
	return s.repo.FindAll(activeOnly)
}

func (s *roleService) GetRoleByID(id string) (*model.Role, error) {
	return s.repo.FindByID(id)
}

func (s *roleService) GetRoleByCode(code string) (*model.Role, error) {
	return s.repo.FindByCode(normalizeCode(code))
}

func (s *roleService) CreateRole(input CreateRoleInput) (*model.Role, error) {
	code := normalizeCode(input.Code)
	if !codeRegex.MatchString(code) {
		return nil, errors.New("code role hanya boleh berisi huruf kecil, angka, dan underscore")
	}

	existing, err := s.repo.FindByCode(code)
	if err == nil && existing != nil {
		return nil, errors.New("code role sudah terdaftar")
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}

	role := &model.Role{
		Code:        code,
		Name:        strings.TrimSpace(input.Name),
		Description: input.Description,
		IsSystem:    input.IsSystem,
		IsActive:    isActive,
	}

	if err := s.repo.Create(role); err != nil {
		return nil, err
	}
	return role, nil
}

func (s *roleService) UpdateRole(id string, input UpdateRoleInput) (*model.Role, error) {
	role, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("role tidak ditemukan")
		}
		return nil, err
	}

	role.Name = strings.TrimSpace(input.Name)
	role.Description = input.Description

	if input.IsActive != nil {
		if role.IsSystem && !*input.IsActive {
			return nil, errors.New("system role tidak dapat dinonaktifkan")
		}
		role.IsActive = *input.IsActive
	}

	if err := s.repo.Update(role); err != nil {
		return nil, err
	}
	return role, nil
}

func (s *roleService) DeleteRole(id string) error {
	role, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("role tidak ditemukan")
		}
		return err
	}

	if role.IsSystem {
		return errors.New("system role tidak dapat dihapus")
	}

	return s.repo.Delete(id)
}

func (s *roleService) SeedDefaultRoles() error {
	defaults := []CreateRoleInput{
		{Code: "admin", Name: "Administrator", IsSystem: true},
		{Code: "pengajar", Name: "Pengajar", IsSystem: false},
		{Code: "user", Name: "Pengguna Umum", IsSystem: true},
	}

	for _, d := range defaults {
		_, err := s.repo.FindByCode(d.Code)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if _, createErr := s.CreateRole(d); createErr != nil {
				return createErr
			}
		}
	}
	return nil
}