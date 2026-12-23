package dto

// RecoveryCodeRequest asks for a new recovery code.
type RecoveryCodeRequest struct {
	CurrentPassword string `json:"currentPassword" binding:"required,max=200"`
}

// RecoveryCodeResponse is the only time the code is ever shown.
type RecoveryCodeResponse struct {
	Code string `json:"code"`
}

// RecoverRequest replaces a forgotten password.
type RecoverRequest struct {
	Email       string `json:"email" binding:"required,email,max=254"`
	Code        string `json:"code" binding:"required,max=50"`
	NewPassword string `json:"newPassword" binding:"required"`
}
