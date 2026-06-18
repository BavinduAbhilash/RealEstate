package repository

import "time"

type UploadSessionInput struct {
	UserID     string
	PropertyID string
	MediaType  string
	Purpose    string
}

type UploadSession struct {
	ID           string
	UserID       string
	PropertyID   string
	MediaType    string
	Purpose      string
	StoragePath  string
	UploadStatus string
	ExpiresAt    *time.Time
	CreatedAt    time.Time
}

type MediaAssetInput struct {
	ID            string
	OwnerUserID   string
	PropertyID    string
	MediaType     string
	Purpose       string
	StoragePath   string
	ContentType   string
	SizeBytes     int64
	Checksum      string
	Visibility    string
	PublicURL     string
	StorageBucket string
}

type MediaAsset struct {
	ID            string
	OwnerUserID   string
	PropertyID    string
	MediaType     string
	Purpose       string
	StorageBucket string
	StoragePath   string
	PublicURL     string
	ContentType   string
	SizeBytes     int64
	Checksum      string
	Status        string
	Visibility    string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
