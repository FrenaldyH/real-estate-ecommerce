package repository

import (
	"errors"

	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/model"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/logger"
	"gorm.io/gorm"
)

// Interface

type UserRepository interface {
	Create(user *model.User) error
	FindByID(id uint) (*model.User, error)
	FindByNIK(nik string) (*model.User, error)
	FindByEmail(email string) (*model.User, error)
	FindByUsername(username string) (*model.User, error)
	FindAll() ([]model.User, error)
	Update(id uint, data map[string]any) (*model.User, error)
	Delete(id uint) error
}

// Implement

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

// Method

func (r *userRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

func (r *userRepository) FindByID(id uint) (*model.User, error) {
	var user model.User
	err := r.db.First(&user, id).Error
	if err != nil {
		logger.Log.Info("ID not found")
		return nil, err
	}

	return &user, err
}

func (r *userRepository) FindByNIK(nik string) (*model.User, error) {
	var user model.User
	err := r.db.Where("nik = ?", nik).First(&user).Error
	if err != nil {
		logger.Log.Info("NIK not found")
		return nil, err
	}

	return &user, err
}

func (r *userRepository) FindByEmail(email string) (*model.User, error) {
	var user model.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		logger.Log.Info("Email not found")
		return nil, err
	}

	return &user, err
}

func (r *userRepository) FindByUsername(username string) (*model.User, error) {
	var user model.User
	err := r.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		logger.Log.Info("Username not found")
		return nil, err
	}

	return &user, err
}

func (r *userRepository) FindAll() ([]model.User, error) {
	var users []model.User
	err := r.db.Find(&users).Error
	return users, err
}

func (r *userRepository) Update(id uint, data map[string]any) (*model.User, error) {
	err := r.db.Model(&model.User{}).
		Where("id = ?", id).
		Updates(data).Error
	if err != nil {
		logger.Log.Info("Failed to update user")
		return nil, errors.New("Failed to update user")
	}

	var user model.User
	err = r.db.First(&user, id).Error
	if err != nil {
		logger.Log.Info("Failed ro fetch user data from database")
		return nil, errors.New("Failed ro fetch user data from database")
	}

	return &user, nil
}

// Delete removes the account together with its agent profile, which also hides its listings.
func (r *userRepository) Delete(id uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", id).Delete(&model.Agent{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.User{}, id).Error
	})
}
