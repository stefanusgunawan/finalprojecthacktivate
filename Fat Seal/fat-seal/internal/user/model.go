package user

type User struct {
	ID       int    `json:"id"`
	Email    string `json:"email"`
	Password string `json:"-"` // don't expose in JSON
	Role     string `json:"role"`
}
