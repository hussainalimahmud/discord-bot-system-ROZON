package models

import "strings"

type Prisoner struct {
	UserID     string
	SavedRoles string
	JailedBy   string
	JailedAt   int64
	ReleaseAt  *int64
}

func (p *Prisoner) SavedRoleIDs() []string {
	if strings.TrimSpace(p.SavedRoles) == "" {
		return []string{}
	}
	parts := strings.Split(p.SavedRoles, ",")
	roles := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			roles = append(roles, trimmed)
		}
	}
	return roles
}
