package models

type JwtToken struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type SignInInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type SignUpInput struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

type SignInOutput struct {
	User  *UserBS   `json:"user"`
	Token *JwtToken `json:"token"`
}

type SignUpOutput struct {
	User  *UserBS   `json:"user"`
	Token *JwtToken `json:"token"`
}

type RefreshTokenInput struct {
	RefreshToken string `json:"refresh_token"`
}
type RefreshTokenOutput struct {
	Token *JwtToken `json:"token"`
}
