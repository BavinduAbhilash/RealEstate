package gateway

import memory "github.com/cryptogate/realestate/services/api-gateway/internal/db/memory"

// Service is the gateway orchestration boundary. The current development
// adapter is in-memory; production adapters can replace it without changing
// API task packages.
type GatewayRuntime = memory.Store

func NewGatewayRuntime() *GatewayRuntime { return memory.NewStore() }

const (
	StatusApproved            = memory.StatusApproved
	StatusRejected            = memory.StatusRejected
	StatusPublished           = memory.StatusPublished
	StatusUnpublished         = memory.StatusUnpublished
	StatusPendingReview       = memory.StatusPendingReview
	StatusPaymentProcessing   = memory.StatusPaymentProcessing
	StatusTourQualityChecking = memory.StatusTourQualityChecking
	StatusTourPaymentRequired = memory.StatusTourPaymentRequired
	StatusTourPublished       = memory.StatusTourPublished
	StatusTourCancelled       = memory.StatusTourCancelled
)

var (
	ErrNotFound   = memory.ErrNotFound
	ErrForbidden  = memory.ErrForbidden
	ErrConflict   = memory.ErrConflict
	ErrValidation = memory.ErrValidation
)

type User = memory.User
type Listing = memory.Listing
type Feature = memory.Feature
type MediaAsset = memory.MediaAsset
type UploadSession = memory.UploadSession
type OwnerVerification = memory.OwnerVerification
type PropertyDocument = memory.PropertyDocument
type TrustScore = memory.TrustScore
type PaymentOrder = memory.PaymentOrder
type PaymentTransaction = memory.PaymentTransaction
type Invoice = memory.Invoice
type InvoiceItem = memory.InvoiceItem
type Refund = memory.Refund
type SellerCredit = memory.SellerCredit
type Tour = memory.Tour
type TourJob = memory.TourJob
type TourAsset = memory.TourAsset
type TourRoom = memory.TourRoom
type TourNode = memory.TourNode
type TourEdge = memory.TourEdge
type TourHotspot = memory.TourHotspot
type Manifest = memory.Manifest
type ManifestAsset = memory.ManifestAsset
type ManifestRoom = memory.ManifestRoom
type ManifestNode = memory.ManifestNode
type ManifestHotspot = memory.ManifestHotspot
type ReconstructionJob = memory.ReconstructionJob
type AIJob = memory.AIJob
type GeneratedMetadata = memory.GeneratedMetadata
type Lead = memory.Lead
type AnalyticsEvent = memory.AnalyticsEvent
type DailyPropertyStats = memory.DailyPropertyStats
type NotificationOutbox = memory.NotificationOutbox
type AuditLog = memory.AuditLog

type ListingInput = memory.ListingInput
type MediaInput = memory.MediaInput
type LeadInput = memory.LeadInput
type AnalyticsInput = memory.AnalyticsInput
type PaymentOrderInput = memory.PaymentOrderInput
type TourJobInput = memory.TourJobInput
type VerificationInput = memory.VerificationInput
type DocumentInput = memory.DocumentInput
type WebhookInput = memory.WebhookInput
type StatusInput = memory.StatusInput
type RejectInput = memory.RejectInput
type RefundInput = memory.RefundInput
type CreditInput = memory.CreditInput
type TourNodeInput = memory.TourNodeInput
type TourEdgeInput = memory.TourEdgeInput
