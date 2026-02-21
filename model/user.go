package model

type User struct {
	ID       string `bson:"_id,omitempty" json:"id"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type CreateUserInput struct {
	Username        string `json:"username"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirmPassword"`
}

type LoginInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type UserJWT struct {
	ID       string
	Username string
}
