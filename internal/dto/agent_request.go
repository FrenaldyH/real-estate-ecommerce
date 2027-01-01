package dto

import "github.com/FrenaldyH/real-estate-ecommerce/backend/internal/model"

type CreateAgentRequest struct {
	BioDescription *string `json:"bio_description" binding:"omitempty,min=10,max=1000"`
	AgencyID       *uint   `json:"agency_id"       binding:"omitempty"`
	SIUP4          *string `json:"siup4"           binding:"omitempty,min=5,max=50"`
}

// SetAgentStatusRequest is the owner's decision on an application.
type SetAgentStatusRequest struct {
	Status model.AgentStatus `json:"status" binding:"required,oneof=approved rejected"`
}

type GetAgentRequest struct {
	Username string `json:"username" binding:"required,max=50"`
}

type GetTopAgentRequest struct {
	Limit uint `json:"limit" binding:"default=0"`
}

// UpdateAgentRequest takes the user fields and the agent fields in one flat object.
type UpdateAgentRequest struct {
	ModifyUserRequest

	BioDescription *string `json:"bio_description" binding:"omitempty,min=10,max=1000"`
	AgencyID       *uint   `json:"agency_id"       binding:"omitempty"`
	SIUP4          *string `json:"siup4"           binding:"omitempty,min=5,max=50"`
}
