package dtos

// Supporter is the public view of a supporter: never their Patreon id or role.
type Supporter struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
