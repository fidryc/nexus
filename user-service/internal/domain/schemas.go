package domain

type UserSchema struct {
	Username       string
	Email          string
	HashedPassword string
}

type UserCreateSchema struct {
	Username string
	Email    string
	password string
}
