package users

import (
	"github.com/yohannesmulat/freelance-platform-backend/internal/config"
)

type Repository struct{}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) Create(user *User) error {
	return config.DB.Create(user).Error
}

func (r *Repository) FindByID(id string) (*User, error) {
	var user User
	err := config.DB.Where("id = ?", id).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) FindByEmail(email string) (*User, error) {
	var user User
	err := config.DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) Update(user *User) error {
	return config.DB.Save(user).Error
}

func (r *Repository) Delete(id string) error {
	return config.DB.Delete(&User{}, "id = ?", id).Error
}

func (r *Repository) UpdateGetStreamUserID(userID, getStreamUserID string) error {
	return config.DB.Model(&User{}).Where("id = ?", userID).Update("get_stream_user_id", &getStreamUserID).Error
}

