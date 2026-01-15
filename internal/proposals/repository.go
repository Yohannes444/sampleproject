package proposals

import (
	"github.com/yohannesmulat/freelance-platform-backend/internal/config"
)

type Repository struct{}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) Create(proposal *Proposal) error {
	return config.DB.Create(proposal).Error
}

func (r *Repository) FindByID(id string) (*Proposal, error) {
	var proposal Proposal
	err := config.DB.Where("id = ?", id).First(&proposal).Error
	if err != nil {
		return nil, err
	}
	return &proposal, nil
}

func (r *Repository) FindByProjectID(projectID string) ([]Proposal, error) {
	var proposals []Proposal
	err := config.DB.Where("project_id = ?", projectID).Order("created_at DESC").Find(&proposals).Error
	return proposals, err
}

func (r *Repository) FindBySenderID(senderID string, limit, offset int) ([]Proposal, error) {
	var proposals []Proposal
	query := config.DB.Where("sender_id = ?", senderID)
	
	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}
	
	err := query.Order("created_at DESC").Find(&proposals).Error
	return proposals, err
}

func (r *Repository) FindByReceiverID(receiverID string, limit, offset int) ([]Proposal, error) {
	var proposals []Proposal
	query := config.DB.Where("receiver_id = ?", receiverID)
	
	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}
	
	err := query.Order("created_at DESC").Find(&proposals).Error
	return proposals, err
}

func (r *Repository) Update(proposal *Proposal) error {
	return config.DB.Save(proposal).Error
}

func (r *Repository) Delete(id string) error {
	return config.DB.Delete(&Proposal{}, "id = ?", id).Error
}

