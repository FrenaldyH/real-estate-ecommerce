package dto

// CreateWishlistRequest names the property; the user always comes from the token.
type CreateWishlistRequest struct {
	PropertyID uint `json:"property_id" binding:"required"`
}
