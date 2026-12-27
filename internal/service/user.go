package service

import (
	"errors"

	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/dto"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/model"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/repository"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/hash"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/logger"
)

// Interface

type UserService interface {
	CreateUser(req dto.CreateUserRequest) (*dto.UserResponse, error)
	CreateOwner(req dto.CreateUserRequest) (*dto.UserResponse, error)
	GetUser(req dto.GetUserRequest) (*dto.UserResponse, error)
	GetPublicUser(req dto.GetUserRequest) (*dto.PublicUserResponse, error)
	GetUsers() ([]dto.PublicUserResponse, error)
	PutUser(username string, req dto.ModifyUserRequest) (*dto.UserResponse, error)
	DeleteUser(username string) error
}

// Implement

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

// Helper

func userModelToUserResponse(u *model.User) *dto.UserResponse {
	return &dto.UserResponse{
		ID:          u.ID,
		NIK:         u.NIK,
		Username:    u.Username,
		FullName:    u.FullName,
		Email:       u.Email,
		PhoneNumber: u.PhoneNumber,
		Role:        u.Role,
		CreatedAt:   u.CreatedAt,
	}
}

// userModelToPublicResponse keeps only the fields that are safe to show to everyone.
func userModelToPublicResponse(u *model.User) dto.PublicUserResponse {
	return dto.PublicUserResponse{ID: u.ID, Username: u.Username, FullName: u.FullName, Role: u.Role}
}

// profileChanges checks an update and returns the columns to write.
// Users and agents share it, so both follow the same password rule.
func profileChanges(repo repository.UserRepository, user *model.User, req dto.ModifyUserRequest) (map[string]any, error) {
	data := map[string]any{}
	if req.NIK != nil {
		if other, _ := repo.FindByNIK(*req.NIK); other != nil && other.ID != user.ID {
			return nil, errors.New("NIK has already been registered")
		}
		data["nik"] = *req.NIK
	}
	if req.Email != nil {
		if other, _ := repo.FindByEmail(*req.Email); other != nil && other.ID != user.ID {
			return nil, errors.New("Email is already registered")
		}
		data["email"] = *req.Email
	}
	if req.FullName != nil {
		data["full_name"] = *req.FullName
	}
	if req.PhoneNumber != nil {
		data["phone_number"] = *req.PhoneNumber
	}
	if req.Password != nil {
		if !hash.CheckPassword(user.Password, req.OldPassword) {
			return nil, errors.New("Old password is wrong")
		}
		hashed, err := hash.HashPassword(*req.Password)
		if err != nil {
			return nil, errors.New("Failed hashing password")
		}
		data["password"] = hashed
	}
	return data, nil
}

// Method

func (s *userService) CreateUser(req dto.CreateUserRequest) (*dto.UserResponse, error) {
	return s.create(req, model.RoleUser)
}

// CreateOwner makes a site owner. No HTTP route reaches it, only the create-owner command.
func (s *userService) CreateOwner(req dto.CreateUserRequest) (*dto.UserResponse, error) {
	return s.create(req, model.RoleOwner)
}

func (s *userService) create(req dto.CreateUserRequest, role model.UserRole) (*dto.UserResponse, error) {
	// [CEK EMAIL DUPLIKAT]
	existEmail, _ := s.repo.FindByEmail(req.Email)
	if existEmail != nil {
		logger.Log.Info("Email is already registered")
		return nil, errors.New("Email is already registered")
	}

	// [CEK NIK DUPLIKAT]
	existNIK, _ := s.repo.FindByNIK(req.NIK)
	if existNIK != nil {
		logger.Log.Info("NIK is already registered")
		return nil, errors.New("NIK has already been registered")
	}

	// [CEK USERNAME DUPLIKAT]
	existUsername, _ := s.repo.FindByUsername(req.Username)
	if existUsername != nil {
		logger.Log.Info("Username is already registered")
		return nil, errors.New("Username is already registered")
	}

	// [HASH PASSWORD]
	hashed, err := hash.HashPassword(req.Password)
	if err != nil {
		return nil, errors.New("Failed hashing password")
	}

	user := &model.User{
		NIK:         req.NIK,
		Username:    req.Username,
		FullName:    req.FullName,
		Email:       req.Email,
		PhoneNumber: req.PhoneNumber,
		Password:    hashed,
		Role:        role,
	}

	if err := s.repo.Create(user); err != nil {
		logger.Log.Error("Failed to create account")
		return nil, errors.New("Failed to registered account")
	}

	return userModelToUserResponse(user), nil
}

func (s *userService) GetUser(req dto.GetUserRequest) (*dto.UserResponse, error) {
	// [CEK USERNAME]
	user, _ := s.repo.FindByUsername(req.Username)
	if user == nil {
		logger.Log.Info("Username not found")
		return nil, errors.New("Username not found")
	}

	return userModelToUserResponse(user), nil
}

// GetPublicUser returns the profile that other people may see.
func (s *userService) GetPublicUser(req dto.GetUserRequest) (*dto.PublicUserResponse, error) {
	user, _ := s.repo.FindByUsername(req.Username)
	if user == nil {
		logger.Log.Info("Username not found")
		return nil, errors.New("Username not found")
	}

	res := userModelToPublicResponse(user)
	return &res, nil
}

func (s *userService) GetUsers() ([]dto.PublicUserResponse, error) {
	users, _ := s.repo.FindAll()
	if len(users) == 0 {
		logger.Log.Info("No user found")
		return nil, errors.New("No user found")
	}

	var res []dto.PublicUserResponse
	for _, a := range users {
		res = append(res, userModelToPublicResponse(&a))
	}

	return res, nil
}

func (s *userService) PutUser(username string, req dto.ModifyUserRequest) (*dto.UserResponse, error) {
	// [CEK USERNAME]
	user, _ := s.repo.FindByUsername(username)
	if user == nil {
		logger.Log.Info("Username not found")
		return nil, errors.New("Username not found")
	}

	data, err := profileChanges(s.repo, user, req)
	if err != nil {
		return nil, err
	}

	updatedData, err := s.repo.Update(user.ID, data)
	if err != nil {
		logger.Log.Info("Failed to updated user")
		return nil, err
	}

	return userModelToUserResponse(updatedData), nil
}

func (s *userService) DeleteUser(username string) error {
	user, _ := s.repo.FindByUsername(username)
	if user == nil {
		logger.Log.Info("Username not found")
		return errors.New("Username not found")
	}
	return s.repo.Delete(user.ID)
}
