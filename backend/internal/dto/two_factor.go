package dto

// TwoFactorSetupRequest starts the setup.
type TwoFactorSetupRequest struct {
	CurrentPassword string `json:"currentPassword" binding:"required,max=200"`
}

// TwoFactorSetupResponse is what the authenticator app needs.
type TwoFactorSetupResponse struct {
	Secret string `json:"secret"`
	URI    string `json:"uri"`
}

// TwoFactorEnableRequest proves that the app works.
type TwoFactorEnableRequest struct {
	Code string `json:"code" binding:"required,max=10"`
}

// TwoFactorDisableRequest switches two-factor sign-in off.
type TwoFactorDisableRequest struct {
	CurrentPassword string `json:"currentPassword" binding:"required,max=200"`
	Code            string `json:"code" binding:"required,max=10"`
}
