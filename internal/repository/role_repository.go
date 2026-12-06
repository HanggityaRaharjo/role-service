package repository

import (
	"role-service/internal/model"

	"gorm.io/gorm"
)

type RoleRepository interface {
	FindAll(activeOnly bool) ([]model.Role, error)
	FindByID(id string) (*model.Role, error)
	FindByCode(code string) (*model.Role, error)
	Create(role *model.Role) error
	Update(role *model.Role) error
	Delete(id string) error
}

type roleRepository struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) RoleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) FindAll(activeOnly bool) ([]model.Role, error) {
	var roles []model.Role
	query := r.db.Order("created_at ASC")
	if activeOnly {
		query = query.Where("is_active = ?", true)
	}
	err := query.Find(&roles).Error
	return roles, err
}

func (r *roleRepository) FindByID(id string) (*model.Role, error) {
	var role model.Role
	if err := r.db.First(&role, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) FindByCode(code string) (*model.Role, error) {
	var role model.Role
	if err := r.db.First(&role, "code = ?", code).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) Create(role *model.Role) error {
	return r.db.Create(role).Error
}

func (r *roleRepository) Update(role *model.Role) error {
	return r.db.Save(role).Error
}

func (r *roleRepository) Delete(id string) error {
	return r.db.Delete(&model.Role{}, "id = ?", id).Error
}