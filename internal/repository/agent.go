package repository

import (
	"errors"
	"fmt"

	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/model"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/logger"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Interface

type AgentRepository interface {
	FindByID(id uint) (*model.Agent, error)
	FindByUserID(userID uint) (*model.Agent, error)
	FindApproved(limit int) ([]model.Agent, error)
	FindApplications() ([]model.Agent, error)
	Save(agent *model.Agent) error
	SetStatus(agent *model.Agent, status model.AgentStatus) error
	FindBySIUP4(siup4 string) (*model.Agent, error)
	FindAgentIDByUsername(username string) (uint, error)
	Update(id uint, agentData map[string]any, userData map[string]any) (*model.Agent, error)
	Delete(id uint) error
}

// Implement

type agentRepository struct {
	db *gorm.DB
}

func NewAgentRepository(db *gorm.DB) AgentRepository {
	return &agentRepository{db: db}
}

// Helper

func (r *agentRepository) baseQuery() *gorm.DB {
	return r.db.
		Joins("User").
		Joins("Agency")
}

// Method

func (r *agentRepository) FindByID(id uint) (*model.Agent, error) {
	var agent model.Agent
	err := r.baseQuery().
		First(&agent, id).Error
	if err != nil {
		logger.Log.Info("ID not found")
		return nil, err
	}

	return &agent, err
}

func (r *agentRepository) FindByUserID(userID uint) (*model.Agent, error) {
	var agent model.Agent
	err := r.baseQuery().
		Where("agents.user_id = ?", userID).
		First(&agent).Error
	if err != nil {
		logger.Log.Info("User ID not found")
		return nil, err
	}

	return &agent, err
}

func (r *agentRepository) FindBySIUP4(siup4 string) (*model.Agent, error) {
	var agent model.Agent
	err := r.db.
		Where("siup4 = ?", siup4).
		First(&agent).Error
	if err != nil {
		logger.Log.Info("SIUP4 not found")
		return nil, err
	}

	return &agent, err
}

// FindApproved lists the public agents, best sellers first. A limit of -1 returns all of them.
func (r *agentRepository) FindApproved(limit int) ([]model.Agent, error) {
	var agents []model.Agent
	err := r.baseQuery().
		Where("agents.status = ?", model.AgentApproved).
		Order("agents.total_properties_sold DESC, agents.id").
		Limit(limit).
		Find(&agents).Error
	return agents, err
}

// FindApplications lists every agent for the owner, with undecided applications first.
func (r *agentRepository) FindApplications() ([]model.Agent, error) {
	var agents []model.Agent
	err := r.baseQuery().
		Order(clause.Expr{SQL: "agents.status = ? DESC, agents.id DESC", Vars: []any{model.AgentPending}}).
		Find(&agents).Error
	return agents, err
}

// Save writes every column of the agent itself, but not its user or agency.
func (r *agentRepository) Save(agent *model.Agent) error {
	return r.db.Omit(clause.Associations).Save(agent).Error
}

// SetStatus stores the decision and gives or takes the agent role in one transaction,
// so the two can never disagree.
func (r *agentRepository) SetStatus(agent *model.Agent, status model.AgentStatus) error {
	role := model.RoleUser
	if status == model.AgentApproved {
		role = model.RoleAgent
	}
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Agent{}).Where("id = ?", agent.ID).Update("status", status).Error; err != nil {
			return err
		}
		return tx.Model(&model.User{}).Where("id = ?", agent.UserID).Update("role", role).Error
	})
}

func (r *agentRepository) Update(id uint, agentData map[string]any, userData map[string]any) (*model.Agent, error) {
	var updatedAgent *model.Agent

	err := r.db.Transaction(func(tx *gorm.DB) error {
		// [CARI DATA AGENT]
		agent, _ := r.FindByID(id)
		if agent == nil {
			return errors.New("Agent not found")
		}

		// [UPDATE TABEL USER]
		if len(userData) > 0 {
			if err := tx.Model(&model.User{}).
				Where("id = ?", agent.UserID).
				Updates(userData).Error; err != nil {
				return errors.New("Failed to update user data")
			}
		}

		// [UPDATE TABEL AGENT]
		if len(agentData) > 0 {
			if err := tx.Model(&model.Agent{}).
				Where("id = ?", agent.ID).
				Updates(agentData).Error; err != nil {
				return errors.New("Failed to update agent data")
			}
		}

		if err := tx.Joins("User").
			Joins("Agency").
			Where("agents.id = ?", agent.ID).
			First(&agent).Error; err != nil {
			return errors.New("Failed fetch data")
		}

		updatedAgent = agent
		return nil
	})
	if err != nil {
		return nil, err
	}

	return updatedAgent, nil
}

func (r *agentRepository) Delete(id uint) error {
	return r.db.Delete(&model.Agent{}, id).Error
}

func (r *agentRepository) FindAgentIDByUsername(username string) (uint, error) {
	var agent model.Agent

	err := r.db.
		Joins("JOIN users ON users.id = agents.user_id").
		Where("users.username = ? AND users.deleted_at IS NULL", username).
		First(&agent).Error
	if err != nil {
		logger.Log.Error(fmt.Sprintf("Agent not found for username %s: %v", username, err))
		return 0, errors.New("agent profile not found")
	}

	return agent.ID, nil
}
