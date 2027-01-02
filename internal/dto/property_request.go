package dto

import "github.com/FrenaldyH/real-estate-ecommerce/backend/internal/model"

// PropertyFilter holds the query parameters of GET /api/property. All of them can be combined.
type PropertyFilter struct {
	Q           string   `form:"q"            binding:"max=100"`
	City        string   `form:"city"         binding:"max=100"`
	Province    string   `form:"province"     binding:"max=100"`
	Type        string   `form:"type"         binding:"max=50"`
	Status      string   `form:"status"       binding:"omitempty,oneof=available sold rented inactive all"`
	ListingType string   `form:"listing-type" binding:"omitempty,oneof=dijual disewa"`
	Min         *float64 `form:"min"          binding:"omitempty,gte=0"`
	Max         *float64 `form:"max"          binding:"omitempty,gte=0"`
	Agent       uint     `form:"agent"`
	Sort        string   `form:"sort"         binding:"omitempty,oneof=newest price-asc price-desc"`
	Page        int      `form:"page,default=1"   binding:"min=1,max=10000"`
	Limit       int      `form:"limit,default=12" binding:"min=1,max=50"`
}

// SuggestQuery holds the text typed so far in the search box.
type SuggestQuery struct {
	Q string `form:"q" binding:"required,min=2,max=100"`
}

type CreatePropertyRequest struct {
	PropertyTypeID uint    `json:"property_type_id" binding:"required"`
	Title          string  `json:"title"            binding:"required,min=10,max=255"`
	Description    string  `json:"description"      binding:"required,min=20"`
	Price          float64 `json:"price"           binding:"required,gt=0"`
	Address        string  `json:"address"          binding:"required,min=10,max=255"`
	City           string  `json:"city"             binding:"required,min=3,max=100"`
	Province       string  `json:"province"         binding:"required,min=3,max=100"`

	ListingType   model.ListingType   `json:"listing_type"   binding:"required,oneof=dijual disewa"`
	PaymentMethod model.PaymentMethod `json:"payment_method" binding:"required,oneof=cash kpr cash_bertahap all"`

	IsNegotiable    bool    `json:"is_negotiable"    binding:"omitempty"`
	FacingDirection *string `json:"facing_direction" binding:"omitempty,min=2,max=20"`
	HasCarAccess    bool    `json:"has_car_access"   binding:"omitempty"`
	ElectricalPower int     `json:"electrical_power" binding:"omitempty,gte=0"`

	// Zero is a real value here: land has no building, and an apartment has no land.
	LandSize     int     `json:"land_size"        binding:"gte=0"`
	BuildingSize int     `json:"building_size"    binding:"gte=0"`
	Floors       int     `json:"floors"           binding:"gte=0"`
	Certificate  string  `json:"certificate"      binding:"required,max=3"`
	Furnishing   string  `json:"furnishing"       binding:"required,max=30"`
	YearBuilt    int     `json:"year_built"       binding:"omitempty,gt=1900"`
	RentPeriod   *string `json:"rent_period"      binding:"omitempty,oneof=- Monthly Yearly"`

	ImbPbb bool `json:"imb_pbb" binding:"omitempty"`
}

// UpdatePropertyRequest lists every field an agent may change; nil means "leave as is".
// Fields that are not here (id, agent_id, is_featured) are ignored on purpose.
type UpdatePropertyRequest struct {
	PropertyTypeID *uint    `json:"property_type_id" binding:"omitempty,gt=0"`
	Title          *string  `json:"title"            binding:"omitempty,min=10,max=255"`
	Description    *string  `json:"description"      binding:"omitempty,min=20"`
	Price          *float64 `json:"price"            binding:"omitempty,gt=0"`
	Address        *string  `json:"address"          binding:"omitempty,min=10,max=255"`
	City           *string  `json:"city"             binding:"omitempty,min=3,max=100"`
	Province       *string  `json:"province"         binding:"omitempty,min=3,max=100"`

	ListingType   *model.ListingType    `json:"listing_type"   binding:"omitempty,oneof=dijual disewa"`
	Status        *model.PropertyStatus `json:"status"         binding:"omitempty,oneof=available sold rented inactive"`
	PaymentMethod *model.PaymentMethod  `json:"payment_method" binding:"omitempty,oneof=cash kpr cash_bertahap all"`

	IsNegotiable    *bool   `json:"is_negotiable"`
	FacingDirection *string `json:"facing_direction" binding:"omitempty,max=20"`
	HasCarAccess    *bool   `json:"has_car_access"`
	ElectricalPower *int    `json:"electrical_power" binding:"omitempty,gte=0"`

	LandSize     *int    `json:"land_size"     binding:"omitempty,gte=0"`
	BuildingSize *int    `json:"building_size" binding:"omitempty,gte=0"`
	Floors       *int    `json:"floors"        binding:"omitempty,gte=0"`
	Certificate  *string `json:"certificate"   binding:"omitempty,min=1,max=3"`
	Furnishing   *string `json:"furnishing"    binding:"omitempty,min=1,max=30"`
	YearBuilt    *int    `json:"year_built"    binding:"omitempty,eq=0|gt=1900"`
	RentPeriod   *string `json:"rent_period"   binding:"omitempty,oneof=- Monthly Yearly"`

	ImbPbb *bool `json:"imb_pbb"`
}

type CreatePropertyTypeRequest struct {
	Name string `json:"name" binding:"required,min=1,max=50"`
}

type CreatePropertyImageRequest struct {
	ImageURL  string `json:"image_url" binding:"required,url,max=255"`
	IsPrimary bool   `json:"is_primary" binding:"omitempty"`
	SortOrder int    `json:"sort_order" binding:"omitempty,gte=0"`
}

type CreateFacilityRequest struct {
	Name string `json:"name" binding:"required,min=1,max=50"`
}

type CreatePropertyFacilityRequest struct {
	FacilityTypeID uint `json:"facility_type_id" binding:"required"`
	Amount         int  `json:"amount"           binding:"required,gte=1"`
}

type CreatePropertyFacilitiesRequest struct {
	Facilities []CreatePropertyFacilityRequest `json:"facilities" binding:"required,min=1,dive"`
}
