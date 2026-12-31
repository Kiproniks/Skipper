package authorization

import "context"

type Repository interface {
	ListRolePermissions(ctx context.Context) (map[string][]string, error)
}

type Permissions struct {
	byRole map[string]map[string]struct{}
}

func LoadPermissions(ctx context.Context, repository Repository) (*Permissions, error) {
	rolePermissions, err := repository.ListRolePermissions(ctx)
	if err != nil {
		return nil, err
	}

	byRole := make(map[string]map[string]struct{}, len(rolePermissions))
	for role, codes := range rolePermissions {
		permissions := make(map[string]struct{}, len(codes))
		for _, code := range codes {
			permissions[code] = struct{}{}
		}
		byRole[role] = permissions
	}

	return &Permissions{byRole: byRole}, nil
}

func (p *Permissions) Allows(role string, permission string) bool {
	_, allowed := p.byRole[role][permission]
	return allowed
}
