package auth

type Claims struct {
	UserID string   `json:"user_id"`
	Email  string   `json:"email,omitempty"`
	Phone  string   `json:"phone,omitempty"`
	Roles  []string `json:"roles"`
}

func (c Claims) HasRole(roles ...string) bool {
	for _, owned := range c.Roles {
		for _, needed := range roles {
			if owned == needed {
				return true
			}
		}
	}
	return false
}
