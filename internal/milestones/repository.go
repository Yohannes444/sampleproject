package milestones

import (
	"github.com/yohannesmulat/freelance-platform-backend/internal/config"
)

type Repository struct{}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) Create(milestone *Milestone) error {
	return config.DB.Create(milestone).Error
}

func (r *Repository) FindByID(id string) (*Milestone, error) {
	var milestone Milestone
	err := config.DB.Where("id = ?", id).First(&milestone).Error
	if err != nil {
		return nil, err
	}
	return &milestone, nil
}

func (r *Repository) FindByProjectID(projectID string) ([]Milestone, error) {
	var milestones []Milestone
	err := config.DB.Where("project_id = ?", projectID).Order("`order` ASC, created_at ASC").Find(&milestones).Error
	return milestones, err
}

func (r *Repository) Update(milestone *Milestone) error {
	return config.DB.Save(milestone).Error
}

func (r *Repository) Delete(id string) error {
	return config.DB.Delete(&Milestone{}, "id = ?", id).Error
}

