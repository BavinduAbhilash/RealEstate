package roles

const (
	Owner         = "OWNER"
	Buyer         = "BUYER"
	Admin         = "ADMIN"
	SuperAdmin    = "SUPER_ADMIN"
	Agent         = "AGENT"
	Photographer  = "PHOTOGRAPHER"
	LegalReviewer = "LEGAL_REVIEWER"
)

func IsAdmin(role string) bool {
	return role == Admin || role == SuperAdmin
}
