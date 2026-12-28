package http

type CreateActivationTokenRequest struct {
	Email string `json:"email"`
}

type CreateActivation200TokenResponse struct {
	Message string `json:"message"`
}

type CreateAuthenticationTokenRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type CreateAuthenticationToken200Response struct {
	Token string `json:"authentication_token"`
}
