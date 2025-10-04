package models

type ShortenRequest struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	ShortenUrl string `json:"shorten_url"`
}

type ShortenResponseWithTime struct {
	LongUrlUrl string `json:"url"`
	TimeUrl    string `json:"time"`
}

type User struct {
	// ID        int    `json:"id"`
	Email     string `json:"email"`
	PassHash  string `json:"password_hash"`
	CreatedAt string `json:"created_at"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

type RegisterRequest struct {
	Email           string `json:"email"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
}

type ChangeThemeRequest struct {
	Theme string `json:"theme"`
}
