package memory

type ListingInput struct {
	Slug                      string            `json:"slug"`
	Title                     string            `json:"title"`
	Description               string            `json:"description"`
	PropertyType              string            `json:"property_type"`
	SaleOrRent                string            `json:"sale_or_rent"`
	PriceLKR                  float64           `json:"price_lkr"`
	Bedrooms                  int               `json:"bedrooms"`
	Bathrooms                 int               `json:"bathrooms"`
	FloorAreaSQFT             float64           `json:"floor_area_sqft"`
	LandSizePerches           float64           `json:"land_size_perches"`
	Floors                    int               `json:"floors"`
	ParkingSpaces             int               `json:"parking_spaces"`
	FurnishedStatus           string            `json:"furnished_status"`
	Country                   string            `json:"country"`
	Province                  string            `json:"province"`
	District                  string            `json:"district"`
	City                      string            `json:"city"`
	Area                      string            `json:"area"`
	AddressPrivate            string            `json:"address_private"`
	LatitudePrivate           float64           `json:"latitude_private"`
	LongitudePrivate          float64           `json:"longitude_private"`
	LatitudePublic            float64           `json:"latitude_public"`
	LongitudePublic           float64           `json:"longitude_public"`
	LocationPrivacy           string            `json:"location_privacy"`
	ExactLocationRevealPolicy string            `json:"exact_location_reveal_policy"`
	Features                  map[string]string `json:"features"`
}

type MediaInput struct {
	PropertyID  string `json:"property_id"`
	MediaType   string `json:"media_type"`
	Purpose     string `json:"purpose"`
	StoragePath string `json:"storage_path"`
	ContentType string `json:"content_type"`
	SizeBytes   int64  `json:"size_bytes"`
	Checksum    string `json:"checksum"`
	Visibility  string `json:"visibility"`
}

type LeadInput struct {
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
	Message   string `json:"message"`
	VisitorID string `json:"visitor_id"`
	Source    string `json:"source"`
}

type AnalyticsInput struct {
	PropertyID   string         `json:"property_id"`
	TourID       string         `json:"tour_id"`
	AnonymousID  string         `json:"anonymous_id"`
	EventType    string         `json:"event_type"`
	EventPayload map[string]any `json:"event_payload"`
}

type PaymentOrderInput struct {
	PropertyID string         `json:"property_id"`
	Purpose    string         `json:"purpose"`
	Amount     float64        `json:"amount"`
	Currency   string         `json:"currency"`
	Metadata   map[string]any `json:"metadata"`
}

type TourJobInput struct {
	VideoMediaAssetID string `json:"video_media_asset_id"`
}

type VerificationInput struct {
	VerificationType string `json:"verification_type"`
}

type DocumentInput struct {
	DocumentType string `json:"document_type"`
	MediaAssetID string `json:"media_asset_id"`
	ContentType  string `json:"content_type"`
	SizeBytes    int64  `json:"size_bytes"`
}

type WebhookInput struct {
	ProviderEventID   string         `json:"provider_event_id"`
	ProviderPaymentID string         `json:"provider_payment_id"`
	OrderID           string         `json:"order_id"`
	Status            string         `json:"status"`
	RawPayload        map[string]any `json:"raw_payload"`
}

type StatusInput struct {
	Status string `json:"status"`
}

type RejectInput struct {
	Reason string `json:"reason"`
}

type RefundInput struct {
	Amount float64 `json:"amount"`
	Reason string  `json:"reason"`
}

type CreditInput struct {
	Amount float64 `json:"amount"`
	Reason string  `json:"reason"`
}

type TourNodeInput struct {
	RoomID       string  `json:"room_id"`
	NodeKey      string  `json:"node_key"`
	PositionX    float64 `json:"position_x"`
	PositionY    float64 `json:"position_y"`
	PositionZ    float64 `json:"position_z"`
	RotationX    float64 `json:"rotation_x"`
	RotationY    float64 `json:"rotation_y"`
	RotationZ    float64 `json:"rotation_z"`
	ThumbnailURL string  `json:"thumbnail_url"`
	SortOrder    int     `json:"sort_order"`
}

type TourEdgeInput struct {
	FromNodeID string `json:"from_node_id"`
	ToNodeID   string `json:"to_node_id"`
	EdgeType   string `json:"edge_type"`
}
