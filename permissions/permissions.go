package permissions

type Permission string

const (
	UsersGet          Permission = "users.get"
	UsersList         Permission = "users.list"
	UsersCreate       Permission = "users.create"
	UsersDelete       Permission = "users.delete"
	SuggestionsGet    Permission = "suggestions.get"
	SuggestionsCreate Permission = "suggestions.create"
)

type Role struct {
	ID          string       `json:"id"`          // e.g., "announcementManager"
	Name        string       `json:"name"`        // e.g., "Announcement Manager"
	Description string       `json:"description"` // e.g., "Can create, edit or delete announcements"
	Permissions []Permission `json:"permissions"`
}

var RolesRegistry = map[string]Role{
	"users.viewer": {
		ID:          "users.viewer",
		Name:        "Users Viewer",
		Description: "Can view users but cannot make changes",
		Permissions: []Permission{UsersGet, UsersList},
	},
	"users.manager": {
		ID:          "users.manager",
		Name:        "Users Manager",
		Description: "Can manage users",
		Permissions: []Permission{UsersGet, UsersList, UsersCreate, UsersDelete},
	},
	"suggestions.viewer": {
		ID:          "suggestions.viewer",
		Name:        "Suggestions Manager",
		Description: "Can manage suggestions",
		Permissions: []Permission{SuggestionsGet},
	},
}

func AllPermissions() []Permission {
	return []Permission{UsersGet, UsersList, UsersCreate, UsersDelete, SuggestionsGet, SuggestionsCreate}
}

// AllRoles exports the registry map into a clean slice for JSON serialization.
func AllRoles() []Role {
	var list []Role
	for _, role := range RolesRegistry {
		list = append(list, role)
	}
	return list
}
