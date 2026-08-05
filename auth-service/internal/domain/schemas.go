package domain

type UserRegisterSchema struct {
	Username string
	Email    string
	Password string
}

type UserLoginSchema struct {
	Email    string
	Password string
}

type TokensSchema struct {
	AccessToken  string
	RefreshToken string
}
