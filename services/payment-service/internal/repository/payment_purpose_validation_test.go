package repository

import (
	"errors"
	"testing"
)

func TestValidatePlatformPaymentPurposeRejectsPropertySalePayments(t *testing.T) {
	if err := ValidatePlatformPaymentPurpose("ai_tour"); err != nil {
		t.Fatalf("ai_tour rejected: %v", err)
	}
	if err := ValidatePlatformPaymentPurpose("property_purchase"); !errors.Is(err, ErrUnsupportedPaymentPurpose) {
		t.Fatalf("property purchase error = %v, want unsupported purpose", err)
	}
}
