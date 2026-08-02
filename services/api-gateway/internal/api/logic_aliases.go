package api

import gatewaylogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/gateway"

type Store = gatewaylogic.Service

func NewStore() *Store { return gatewaylogic.NewService() }

const (
	statusApproved            = gatewaylogic.StatusApproved
	statusRejected            = gatewaylogic.StatusRejected
	statusPublished           = gatewaylogic.StatusPublished
	statusUnpublished         = gatewaylogic.StatusUnpublished
	statusPendingReview       = gatewaylogic.StatusPendingReview
	statusPaymentProcessing   = gatewaylogic.StatusPaymentProcessing
	statusTourQualityChecking = gatewaylogic.StatusTourQualityChecking
	statusTourPaymentRequired = gatewaylogic.StatusTourPaymentRequired
	statusTourPublished       = gatewaylogic.StatusTourPublished
	statusTourCancelled       = gatewaylogic.StatusTourCancelled
)

var (
	errNotFound   = gatewaylogic.ErrNotFound
	errForbidden  = gatewaylogic.ErrForbidden
	errConflict   = gatewaylogic.ErrConflict
	errValidation = gatewaylogic.ErrValidation
)

func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

type User = gatewaylogic.User
type Listing = gatewaylogic.Listing
type Feature = gatewaylogic.Feature
type MediaAsset = gatewaylogic.MediaAsset
type UploadSession = gatewaylogic.UploadSession
type OwnerVerification = gatewaylogic.OwnerVerification
type PropertyDocument = gatewaylogic.PropertyDocument
type TrustScore = gatewaylogic.TrustScore
type PaymentOrder = gatewaylogic.PaymentOrder
type PaymentTransaction = gatewaylogic.PaymentTransaction
type Invoice = gatewaylogic.Invoice
type InvoiceItem = gatewaylogic.InvoiceItem
type Refund = gatewaylogic.Refund
type SellerCredit = gatewaylogic.SellerCredit
type Tour = gatewaylogic.Tour
type TourJob = gatewaylogic.TourJob
type TourAsset = gatewaylogic.TourAsset
type TourRoom = gatewaylogic.TourRoom
type TourNode = gatewaylogic.TourNode
type TourEdge = gatewaylogic.TourEdge
type TourHotspot = gatewaylogic.TourHotspot
type Manifest = gatewaylogic.Manifest
type ManifestAsset = gatewaylogic.ManifestAsset
type ManifestRoom = gatewaylogic.ManifestRoom
type ManifestNode = gatewaylogic.ManifestNode
type ManifestHotspot = gatewaylogic.ManifestHotspot
type ReconstructionJob = gatewaylogic.ReconstructionJob
type AIJob = gatewaylogic.AIJob
type GeneratedMetadata = gatewaylogic.GeneratedMetadata
type Lead = gatewaylogic.Lead
type AnalyticsEvent = gatewaylogic.AnalyticsEvent
type DailyPropertyStats = gatewaylogic.DailyPropertyStats
type NotificationOutbox = gatewaylogic.NotificationOutbox
type AuditLog = gatewaylogic.AuditLog

type ListingInput = gatewaylogic.ListingInput
type MediaInput = gatewaylogic.MediaInput
type LeadInput = gatewaylogic.LeadInput
type AnalyticsInput = gatewaylogic.AnalyticsInput
type PaymentOrderInput = gatewaylogic.PaymentOrderInput
type TourJobInput = gatewaylogic.TourJobInput
type VerificationInput = gatewaylogic.VerificationInput
type DocumentInput = gatewaylogic.DocumentInput
type WebhookInput = gatewaylogic.WebhookInput
type StatusInput = gatewaylogic.StatusInput
type RejectInput = gatewaylogic.RejectInput
type RefundInput = gatewaylogic.RefundInput
type CreditInput = gatewaylogic.CreditInput
type TourNodeInput = gatewaylogic.TourNodeInput
type TourEdgeInput = gatewaylogic.TourEdgeInput
