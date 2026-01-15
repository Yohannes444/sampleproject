package projects

import (
	"github.com/yohannesmulat/freelance-platform-backend/internal/config"
)

type Repository struct{}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) Create(project *Project) error {
	return config.DB.Create(project).Error
}

func (r *Repository) FindByID(id string) (*Project, error) {
	var project Project
	err := config.DB.Where("id = ?", id).First(&project).Error
	if err != nil {
		return nil, err
	}
	return &project, nil
}

func (r *Repository) FindByPrice(price float64) ([]Project, error) {
	var projects []Project
	err := config.DB.Where("budget >= ?", price).Order("budget ASC").Find(&projects).Error
	return projects, err
}

func (r *Repository) FindByClientID(clientID string, limit, offset int) ([]Project, error) {
	var projects []Project
	query := config.DB.Where("client_id = ?", clientID)
	
	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}
	
	err := query.Order("created_at DESC").Find(&projects).Error
	return projects, err
}

func (r *Repository) FindByFreelancerID(freelancerID string, limit, offset int) ([]Project, error) {
	var projects []Project
	query := config.DB.Where("freelancer_id = ?", freelancerID)
	
	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}
	
	err := query.Order("created_at DESC").Find(&projects).Error
	return projects, err
}

func (r *Repository) FindOpenProjects(limit, offset int) ([]Project, error) {
	var projects []Project
	query := config.DB.Where("status = ?", ProjectStatusOpen)
	
	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}
	
	err := query.Order("created_at DESC").Find(&projects).Error
	return projects, err
}

func (r *Repository) Update(project *Project) error {
	return config.DB.Save(project).Error
}

func (r *Repository) Delete(id string) error {
	return config.DB.Delete(&Project{}, "id = ?", id).Error
}

