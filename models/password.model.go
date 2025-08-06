package models

type ForgetPasswordInput struct {
	Email string `json:"email"`
}

type ForgetPasswordOutput struct {
	Success bool `json:"success"`
}

type ResetPasswordInput struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

type ResetPasswordOutput struct {
	User *UserBS `json:"user"`
}
