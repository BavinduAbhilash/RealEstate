package repository

import "time"

type CreatePropertyInput struct {
	ID                        string
	OwnerUserID               string
	Slug                      string
	Title                     string
	Description               string
	PropertyType              string
	SaleOrRent                string
	PriceLKR                  float64
	Bedrooms                  int
	Bathrooms                 int
	FloorAreaSQFT             float64
	LandSizePerches           float64
	Floors                    int
	ParkingSpaces             int
	FurnishedStatus           string
	Country                   string
	Province                  string
	District                  string
	City                      string
	Area                      string
	AddressPrivate            string
	LatitudePrivate           float64
	LongitudePrivate          float64
	LatitudePublic            float64
	LongitudePublic           float64
	LocationPrivacy           string
	ExactLocationRevealPolicy string
	Features                  []FeatureInput
}

type FeatureInput struct {
	Key   string
	Value string
}

type UpdatePropertyInput struct {
	Title           *string
	Description     *string
	PropertyType    *string
	SaleOrRent      *string
	PriceLKR        *float64
	Bedrooms        *int
	Bathrooms       *int
	FloorAreaSQFT   *float64
	LandSizePerches *float64
}

type Property struct {
	ID              string
	OwnerUserID     string
	Slug            string
	Title           string
	Description     string
	PropertyType    string
	SaleOrRent      string
	Status          string
	PriceLKR        float64
	Bedrooms        int
	Bathrooms       int
	FloorAreaSQFT   float64
	LandSizePerches float64
	AITourAvailable bool
	Featured        bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
	PublishedAt     *time.Time
}

type PublicListing struct {
	ID              string      `json:"id"`
	Slug            string      `json:"slug"`
	Title           string      `json:"title"`
	Description     string      `json:"description,omitempty"`
	PropertyType    string      `json:"property_type"`
	SaleOrRent      string      `json:"sale_or_rent"`
	PriceLKR        float64     `json:"price_lkr,omitempty"`
	Bedrooms        int         `json:"bedrooms,omitempty"`
	Bathrooms       int         `json:"bathrooms,omitempty"`
	FloorAreaSQFT   float64     `json:"floor_area_sqft,omitempty"`
	LandSizePerches float64     `json:"land_size_perches,omitempty"`
	AITourAvailable bool        `json:"ai_tour_available"`
	Featured        bool        `json:"featured"`
	Country         string      `json:"country"`
	Province        string      `json:"province,omitempty"`
	District        string      `json:"district,omitempty"`
	City            string      `json:"city,omitempty"`
	Area            string      `json:"area,omitempty"`
	LatitudePublic  float64     `json:"latitude_public,omitempty"`
	LongitudePublic float64     `json:"longitude_public,omitempty"`
	LocationPrivacy string      `json:"location_privacy"`
	TrustScore      *TrustScore `json:"trust_score,omitempty"`
	CreatedAt       time.Time   `json:"created_at"`
	PublishedAt     *time.Time  `json:"published_at,omitempty"`
}

type TrustScore struct {
	PhoneVerified         bool `json:"phone_verified"`
	EmailVerified         bool `json:"email_verified"`
	OwnerIdentityVerified bool `json:"owner_identity_verified"`
	DocumentsUploaded     bool `json:"documents_uploaded"`
	LocationVerified      bool `json:"location_verified"`
	AITourAvailable       bool `json:"ai_tour_available"`
	LawyerReviewed        bool `json:"lawyer_reviewed"`
	Score                 int  `json:"score"`
}

type SearchFilters struct {
	District        string
	City            string
	Area            string
	PropertyType    string
	SaleOrRent      string
	PriceMin        float64
	PriceMax        float64
	Bedrooms        int
	Bathrooms       int
	LandSizeMin     float64
	LandSizeMax     float64
	AITourAvailable *bool
	VerifiedOwner   bool
	Sort            string
	Page            int
	PageSize        int
}
