package dto

type CreateImageRequest struct {
	ImageURL  string `json:"image_url"  binding:"required,http_url,max=255"`
	IsPrimary bool   `json:"is_primary" binding:"omitempty"`
}
