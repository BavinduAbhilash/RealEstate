package repository

import "errors"

var ErrUnsupportedPaymentPurpose = errors.New("unsupported payment purpose")

func ValidatePlatformPaymentPurpose(purpose string) error {
	switch purpose {
	case "verified_listing", "ai_tour", "featured_listing", "subscription", "credit_package", "manual_invoice":
		return nil
	default:
		return ErrUnsupportedPaymentPurpose
	}
}
