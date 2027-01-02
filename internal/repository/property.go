package repository

import (
	"strings"

	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/dto"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/model"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/logger"
	"gorm.io/gorm"
)

// Interface

type PropertyRepository interface {
	Create(p *model.Property) error
	FindByID(id uint) (*model.Property, error)
	FindAll() ([]model.Property, error)
	Search(f dto.PropertyFilter) ([]model.Property, int64, error)
	SuggestCities(text string, limit int) ([]dto.CitySuggestion, error)
	Update(id uint, data *dto.UpdatePropertyRequest) error
	Delete(id uint) error
}

// Implement

type propertyRepository struct {
	db *gorm.DB
}

func NewPropertyRepository(db *gorm.DB) PropertyRepository {
	return &propertyRepository{db: db}
}

// Helper

// fromApprovedAgent hides listings of agents who were deleted or lost their approval.
const fromApprovedAgent = `"Agent".status = ?`

func (r *propertyRepository) baseQuery() *gorm.DB {
	return r.db.
		Joins("PropertyType"). // one-to-one → Joins
		Joins("Agent").        // one-to-one → Joins
		Where(fromApprovedAgent, model.AgentApproved).
		Preload("Images", coverFirst).     // one-to-many → Preload
		Preload("Facilities.FacilityType") // one-to-many → Preload
}

// Method

func (r *propertyRepository) Create(p *model.Property) error {
	return r.db.Create(p).Error
}

func (r *propertyRepository) FindByID(id uint) (*model.Property, error) {
	var p model.Property
	err := r.baseQuery().
		Preload("Agent.User").
		Preload("Agent.Agency").
		First(&p, id).Error
	if err != nil {
		logger.Log.Info("ID not found")
		return nil, err
	}

	return &p, err
}

func (r *propertyRepository) FindAll() ([]model.Property, error) {
	var ps []model.Property
	err := r.baseQuery().
		Find(&ps).Error
	return ps, err
}

// likeEscaper makes user input safe inside a LIKE pattern, so "%" matches only a percent sign.
var likeEscaper = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)

// containsWords keeps rows where every word of text appears somewhere in the SQL expression,
// so "rumah surabaya" finds a house in Surabaya.
func containsWords(q *gorm.DB, expression, text string) *gorm.DB {
	for _, word := range strings.Fields(text) {
		q = q.Where(expression+" ILIKE ?", "%"+likeEscaper.Replace(word)+"%")
	}
	return q
}

// searchText is everything the search box looks at. ILIKE reads every row, which is fast
// enough for thousands of listings; add a pg_trgm index when it is not.
const searchText = `concat_ws(' ', properties.title, properties.address, properties.city,
	properties.province, properties.listing_type, "PropertyType".name)`

// sortOrders maps the public sort names to SQL. The id at the end keeps pages stable.
var sortOrders = map[string]string{
	"":           "properties.is_featured DESC, properties.id DESC",
	"newest":     "properties.id DESC",
	"price-asc":  "properties.price ASC, properties.id DESC",
	"price-desc": "properties.price DESC, properties.id DESC",
}

// Search combines every given filter and returns one page plus the total number of matches.
func (r *propertyRepository) Search(f dto.PropertyFilter) ([]model.Property, int64, error) {
	q := r.db.Model(&model.Property{}).Joins("PropertyType").Joins("Agent").
		Where(fromApprovedAgent, model.AgentApproved)
	q = containsWords(q, searchText, f.Q)
	contains := func(column, value string) {
		if value != "" {
			q = q.Where(column+" ILIKE ?", "%"+likeEscaper.Replace(value)+"%")
		}
	}
	contains("properties.city", f.City)
	contains("properties.province", f.Province)
	if f.Type != "" {
		q = q.Where(`"PropertyType".name = ?`, f.Type)
	}
	switch f.Status {
	case "":
		// An agent hides a listing by making it inactive.
		q = q.Where("properties.status <> ?", model.StatusInactive)
	case "all":
	default:
		q = q.Where("properties.status = ?", f.Status)
	}
	if f.ListingType != "" {
		q = q.Where("properties.listing_type = ?", f.ListingType)
	}
	if f.Min != nil {
		q = q.Where("properties.price >= ?", *f.Min)
	}
	if f.Max != nil {
		q = q.Where("properties.price <= ?", *f.Max)
	}
	if f.Agent != 0 {
		q = q.Where("properties.agent_id = ?", f.Agent)
	}
	q = q.Session(&gorm.Session{}) // lets Count and Find share the same conditions

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var ps []model.Property
	err := q.Preload("Images", coverFirst).Preload("Facilities.FacilityType").
		Order(sortOrders[f.Sort]).Offset((f.Page - 1) * f.Limit).Limit(f.Limit).
		Find(&ps).Error
	return ps, total, err
}

// SuggestCities finds cities by their own or their province's name, the busiest first.
// It counts the same listings that Search shows, so the number matches the results.
func (r *propertyRepository) SuggestCities(text string, limit int) ([]dto.CitySuggestion, error) {
	cities := []dto.CitySuggestion{}
	q := r.db.Model(&model.Property{}).
		Select("properties.city, properties.province, COUNT(*) AS total").
		Joins(`JOIN agents "Agent" ON "Agent".id = properties.agent_id AND "Agent".deleted_at IS NULL`).
		Where(fromApprovedAgent, model.AgentApproved).
		Where("properties.status <> ?", model.StatusInactive)
	err := containsWords(q, "concat_ws(' ', properties.city, properties.province)", text).
		Group("properties.city, properties.province").
		Order("total DESC, properties.city").Limit(limit).
		Scan(&cities).Error
	return cities, err
}

// Update writes only the fields that are set (non-nil) in data.
func (r *propertyRepository) Update(id uint, data *dto.UpdatePropertyRequest) error {
	return r.db.Model(&model.Property{}).
		Where("id = ?", id).
		Updates(data).Error
}

func (r *propertyRepository) Delete(id uint) error {
	return r.db.Delete(&model.Property{}, id).Error
}
