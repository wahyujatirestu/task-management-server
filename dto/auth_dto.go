package dto

// SIGNUP
type SignupRequest struct {
	Email           string `json:"email" validate:"required,email"`
    Username        string `json:"username" validate:"required"`
	Password        string `json:"password" validate:"required,min=8"`
	ConfirmPassword string `json:"confirmPassword" validate:"required,eqfield=Password"`
}

type SignupResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`

	Token string `json:"token"`
}

// LOGIN
type LoginRequest struct {
	Identifier  string `json:"identifier" validate:"required"`
	Password    string `json:"password" validate:"required"`
}


type AuthResponse struct {
	ID				string		`json:"id"`
	Username		string		`json:"username"`
	Email			string		`json:"email"`
	SystemRole		string		`json:"systemRole"`
	AccessToken		string		`json:"accessToken"`
	RefreshToken	string		`json:"refreshToken"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

type TokenOnlyResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token,omitempty"`
}

type UpdateRoleRequest struct {
	Role string `json:"role" binding:"required,oneof=admin panitia user"`
}

type ResendVerificationRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type ResetPasswordRequest struct {
	Token       	string  `json:"token" binding:"required"`
	NewPassword 	string  `json:"new_password" binding:"required,min=8"`
	ConfirmPassword string 	`json:"confirm_password" binding:"required,eqfield=NewPassword"`
}

type ChangePasswordRequest struct {
	OldPassword 	string `json:"old_password" binding:"required"`
	NewPassword 	string `json:"new_password" binding:"required,min=8"`
	ConfirmPassword string `json:"confirm_password" binding:"required,eqfield=NewPassword"`
}