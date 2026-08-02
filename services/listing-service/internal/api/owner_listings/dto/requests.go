package dto

import listinglogic "github.com/cryptogate/realestate/services/listing-service/internal/logic/listings"

type CreateRequest struct {
	Slug                      string                      `json:"slug"`
	Title                     string                      `json:"title"`
	Description               string                      `json:"description"`
	PropertyType              string                      `json:"property_type"`
	SaleOrRent                string                      `json:"sale_or_rent"`
	PriceLKR                  float64                     `json:"price_lkr"`
	Bedrooms                  int                         `json:"bedrooms"`
	Bathrooms                 int                         `json:"bathrooms"`
	FloorAreaSQFT             float64                     `json:"floor_area_sqft"`
	LandSizePerches           float64                     `json:"land_size_perches"`
	Floors                    int                         `json:"floors"`
	ParkingSpaces             int                         `json:"parking_spaces"`
	FurnishedStatus           string                      `json:"furnished_status"`
	Country                   string                      `json:"country"`
	Province                  string                      `json:"province"`
	District                  string                      `json:"district"`
	City                      string                      `json:"city"`
	Area                      string                      `json:"area"`
	AddressPrivate            string                      `json:"address_private"`
	LatitudePrivate           float64                     `json:"latitude_private"`
	LongitudePrivate          float64                     `json:"longitude_private"`
	LatitudePublic            float64                     `json:"latitude_public"`
	LongitudePublic           float64                     `json:"longitude_public"`
	LocationPrivacy           string                      `json:"location_privacy"`
	ExactLocationRevealPolicy string                      `json:"exact_location_reveal_policy"`
	Features                  []listinglogic.FeatureInput `json:"features"`
	FeatureMap                map[string]string           `json:"feature_map"`
}

func (r CreateRequest) Input(ownerID string) listinglogic.CreatePropertyInput {
	features := append([]listinglogic.FeatureInput(nil), r.Features...)
	for key, value := range r.FeatureMap {
		features = append(features, listinglogic.FeatureInput{Key: key, Value: value})
	}
	return listinglogic.CreatePropertyInput{
		OwnerUserID: ownerID, Slug: r.Slug, Title: r.Title, Description: r.Description,
		PropertyType: r.PropertyType, SaleOrRent: r.SaleOrRent, PriceLKR: r.PriceLKR,
		Bedrooms: r.Bedrooms, Bathrooms: r.Bathrooms, FloorAreaSQFT: r.FloorAreaSQFT,
		LandSizePerches: r.LandSizePerches, Floors: r.Floors, ParkingSpaces: r.ParkingSpaces,
		FurnishedStatus: r.FurnishedStatus, Country: r.Country, Province: r.Province,
		District: r.District, City: r.City, Area: r.Area, AddressPrivate: r.AddressPrivate,
		LatitudePrivate: r.LatitudePrivate, LongitudePrivate: r.LongitudePrivate,
		LatitudePublic: r.LatitudePublic, LongitudePublic: r.LongitudePublic,
		LocationPrivacy: r.LocationPrivacy, ExactLocationRevealPolicy: r.ExactLocationRevealPolicy,
		Features: features,
	}
}

type UpdateRequest struct {
	Title           *string  `json:"title"`
	Description     *string  `json:"description"`
	PropertyType    *string  `json:"property_type"`
	SaleOrRent      *string  `json:"sale_or_rent"`
	PriceLKR        *float64 `json:"price_lkr"`
	Bedrooms        *int     `json:"bedrooms"`
	Bathrooms       *int     `json:"bathrooms"`
	FloorAreaSQFT   *float64 `json:"floor_area_sqft"`
	LandSizePerches *float64 `json:"land_size_perches"`
}

func (r UpdateRequest) Input() listinglogic.UpdatePropertyInput {
	return listinglogic.UpdatePropertyInput{
		Title: r.Title, Description: r.Description, PropertyType: r.PropertyType,
		SaleOrRent: r.SaleOrRent, PriceLKR: r.PriceLKR, Bedrooms: r.Bedrooms,
		Bathrooms: r.Bathrooms, FloorAreaSQFT: r.FloorAreaSQFT, LandSizePerches: r.LandSizePerches,
	}
}
