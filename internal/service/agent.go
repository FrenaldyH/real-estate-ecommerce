package service

import (
	"errors"

	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/dto"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/model"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/repository"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/logger"
)

// Interface

type AgentService interface {
	CreateAgent(username string, req dto.CreateAgentRequest) (*dto.AgentResponse, error)
	GetAgent(req dto.GetAgentRequest, viewer string) (*dto.AgentResponse, error)
	TopAgent(req dto.GetTopAgentRequest) ([]dto.AgentResponse, error)
	PutAgent(username string, req dto.UpdateAgentRequest) (*dto.UpdateAgentResponse, error)
	GetAgents() ([]dto.AgentResponse, error)
	GetApplications() ([]dto.AgentResponse, error)
	SetStatus(username string, status model.AgentStatus) error
	DeleteAgent(username string) error
}

// Implement

type agentService struct {
	repo     repository.AgentRepository
	userRepo repository.UserRepository
}

func NewAgentService(repo repository.AgentRepository, userRepo repository.UserRepository) AgentService {
	return &agentService{
		repo:     repo,
		userRepo: userRepo,
	}
}

// Helper

func agentModelToAgentResponse(u *model.Agent) *dto.AgentResponse {
	res := &dto.AgentResponse{
		ID:                  u.ID,
		UserID:              u.UserID,
		BioDescription:      u.BioDescription,
		AgencyID:            u.AgencyID,
		SIUP4:               u.SIUP4,
		TotalPropertiesSold: u.TotalPropertiesSold,
		Status:              u.Status,
		CreatedAt:           u.CreatedAt,
		User:                userModelToPublicResponse(&u.User),
	}
	res.User.PhoneNumber = u.User.PhoneNumber
	if u.Agency != nil {
		res.Agency = &dto.AgencyResponse{ID: u.Agency.ID, AgencyName: u.Agency.AgencyName, Address: u.Agency.Address, PhoneNumber: u.Agency.PhoneNumber}
	}
	return res
}

// agentModelsToResponses always returns a list, so an empty result becomes [] in JSON.
func agentModelsToResponses(agents []model.Agent) []dto.AgentResponse {
	res := []dto.AgentResponse{}
	for _, a := range agents {
		res = append(res, *agentModelToAgentResponse(&a))
	}
	return res
}

// Method

// CreateAgent stores an application. The agent role comes later, when the owner approves it.
func (s *agentService) CreateAgent(username string, req dto.CreateAgentRequest) (*dto.AgentResponse, error) {
	// [CEK USERNAME]
	user, _ := s.userRepo.FindByUsername(username)
	if user == nil {
		logger.Log.Info("Username not found")
		return nil, errors.New("Username not found")
	}
	if user.Role == model.RoleOwner {
		return nil, errors.New("The owner cannot become an agent")
	}

	// [CEK ID] Only a rejected user may apply again; the old row is reused.
	agent, _ := s.repo.FindByUserID(user.ID)
	if agent != nil && agent.Status != model.AgentRejected {
		logger.Log.Info("user has already an agent")
		return nil, errors.New("user has already an agent")
	}
	if agent == nil {
		agent = &model.Agent{UserID: user.ID}
	}

	// [CEK SIUP4 DUPLIKAT]
	if req.SIUP4 != nil {
		if existSIUP4, _ := s.repo.FindBySIUP4(*req.SIUP4); existSIUP4 != nil && existSIUP4.ID != agent.ID {
			logger.Log.Info("SIUP4 has already exist")
			return nil, errors.New("SIUP4 has already exist")
		}
	}

	agent.BioDescription = req.BioDescription
	agent.AgencyID = req.AgencyID
	agent.SIUP4 = req.SIUP4
	agent.Status = model.AgentPending

	if err := s.repo.Save(agent); err != nil {
		logger.Log.Error("Failed to create agent")
		return nil, errors.New("Failed to create agent")
	}

	agentFull, err := s.repo.FindByID(agent.ID)
	if err != nil {
		logger.Log.Info("Failed to get agent data")
		return nil, errors.New("Failed to get agent data")
	}

	return agentModelToAgentResponse(agentFull), nil
}

// GetAgent returns a public agent. An undecided or rejected application is shown only to its applicant.
func (s *agentService) GetAgent(req dto.GetAgentRequest, viewer string) (*dto.AgentResponse, error) {
	// [CEK USERNAME]
	user, _ := s.userRepo.FindByUsername(req.Username)
	if user == nil {
		logger.Log.Info("Username not found")
		return nil, errors.New("Username not found")
	}

	// [CEK AGENT]
	agent, _ := s.repo.FindByUserID(user.ID)
	if agent == nil || (agent.Status != model.AgentApproved && viewer != user.Username) {
		logger.Log.Info("User is not agent")
		return nil, errors.New("User is not agent")
	}

	return agentModelToAgentResponse(agent), nil
}

func (s *agentService) GetAgents() ([]dto.AgentResponse, error) {
	agents, err := s.repo.FindApproved(-1)
	return agentModelsToResponses(agents), err
}

func (s *agentService) TopAgent(req dto.GetTopAgentRequest) ([]dto.AgentResponse, error) {
	agents, err := s.repo.FindApproved(int(req.Limit))
	return agentModelsToResponses(agents), err
}

// GetApplications lists agents of every status for the owner.
func (s *agentService) GetApplications() ([]dto.AgentResponse, error) {
	agents, err := s.repo.FindApplications()
	return agentModelsToResponses(agents), err
}

// SetStatus approves or rejects an agent. Rejecting an approved agent also takes the role away.
func (s *agentService) SetStatus(username string, status model.AgentStatus) error {
	user, _ := s.userRepo.FindByUsername(username)
	if user == nil {
		return errors.New("Username not found")
	}
	agent, _ := s.repo.FindByUserID(user.ID)
	if agent == nil {
		return errors.New("Agent not found")
	}
	return s.repo.SetStatus(agent, status)
}

func (s *agentService) PutAgent(username string, req dto.UpdateAgentRequest) (*dto.UpdateAgentResponse, error) {
	// [CEK USERNAME]
	user, _ := s.userRepo.FindByUsername(username)
	if user == nil {
		logger.Log.Info("Username not found")
		return nil, errors.New("Username not found")
	}

	// [CEK AGENT]
	agent, _ := s.repo.FindByUserID(user.ID)
	if agent == nil {
		logger.Log.Info("Agent not found")
		return nil, errors.New("Agent not found")
	}

	userData, err := profileChanges(s.userRepo, user, req.ModifyUserRequest)
	if err != nil {
		return nil, err
	}

	// Only the fields that were sent change.
	agentData := map[string]any{}
	if req.BioDescription != nil {
		agentData["bio_description"] = *req.BioDescription
	}
	if req.AgencyID != nil {
		agentData["agency_id"] = *req.AgencyID
	}
	if req.SIUP4 != nil {
		if other, _ := s.repo.FindBySIUP4(*req.SIUP4); other != nil && other.ID != agent.ID {
			return nil, errors.New("SIUP4 has already exist")
		}
		agentData["siup4"] = *req.SIUP4
	}

	updatedData, err := s.repo.Update(agent.ID, agentData, userData)
	if err != nil {
		return nil, err
	}

	return &dto.UpdateAgentResponse{
		NIK:            updatedData.User.NIK,
		FullName:       updatedData.User.FullName,
		Email:          updatedData.User.Email,
		PhoneNumber:    updatedData.User.PhoneNumber,
		BioDescription: updatedData.BioDescription,
		AgencyID:       updatedData.AgencyID,
		SIUP4:          updatedData.SIUP4,
	}, nil
}

func (s *agentService) DeleteAgent(username string) error {
	user, _ := s.userRepo.FindByUsername(username)
	if user == nil {
		logger.Log.Info("Username not found")
		return errors.New("Username not found")
	}

	agent, _ := s.repo.FindByUserID(user.ID)
	if agent == nil {
		logger.Log.Info("Agent not found")
		return errors.New("Agent not found")
	}

	if err := s.repo.Delete(agent.ID); err != nil {
		return err
	}

	// Give the normal user role back, mirroring CreateAgent.
	_, err := s.userRepo.Update(user.ID, map[string]any{"role": model.RoleUser})
	return err
}
