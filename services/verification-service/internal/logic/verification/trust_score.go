package verification

func CalculateTrustScore(score TrustScore) int {
	total := 0
	if score.PhoneVerified {
		total += 10
	}
	if score.EmailVerified {
		total += 10
	}
	if score.OwnerIdentityVerified {
		total += 20
	}
	if score.DocumentsUploaded {
		total += 15
	}
	if score.LocationVerified {
		total += 15
	}
	if score.AITourAvailable {
		total += 15
	}
	if score.LawyerReviewed {
		total += 15
	}
	if total > 100 {
		return 100
	}
	return total
}
