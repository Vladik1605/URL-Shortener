package handlers

import (
	"URL-shortener/internal/models"
	"encoding/json"
	"net/http"
	"net/mail"
	"os"
	"time"
)

func (h *Handler) AutorizationHander(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		htmlBytes, err := os.ReadFile("templates/login.html")
		if err != nil {
			http.Error(w, "Error index.html reading", http.StatusNotFound)
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(htmlBytes)
	}

}

func (h *Handler) RegisterHander(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var req models.RegisterRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		if !ValidateEmail(req.Email) {
			http.Error(w, "Invalid email", http.StatusBadRequest)
			return
		}

		if req.ConfirmPassword != req.Password {
			http.Error(w, "Passwords must sovpadat'", http.StatusUnauthorized)
			return
		}

		if _, exists := h.userService.FindByEmail(req.Email); exists {
			http.Error(w, "This User Already exists", http.StatusConflict)
			return
		}

		User := models.User{
			Email:     req.Email,
			PassHash:  req.Password,
			CreatedAt: time.Now().Format(time.RFC3339),
		}

		if err := h.userService.SaveUser(User); err != nil {
			http.Error(w, "Error Saving", http.StatusInternalServerError)
		}

		http.SetCookie(w, &http.Cookie{
			Name:   "RememberSession",
			Value:  req.Email,
			MaxAge: 0,
			Path:   "/",
		})
		w.WriteHeader(http.StatusCreated)
	}
}

func (h *Handler) LoginHander(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var req models.LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		user, exists := h.userService.FindByEmail(req.Email)
		if !exists {
			http.Error(w, "User with email not found", http.StatusUnauthorized)
			return
		}
		if user.PassHash != req.Password {
			http.Error(w, "Incorrect password", http.StatusUnauthorized)
			return
		}
		maxAge := 0
		if req.Remember {
			maxAge = 3600
		}
		http.SetCookie(w, &http.Cookie{
			Name:   "RememberSession",
			Value:  req.Email,
			MaxAge: maxAge,
			Path:   "/",
		})
		// w.WriteHeader(http.StatusOK)
		http.Redirect(w, r, "/", http.StatusPermanentRedirect)
	}
}

func ValidateEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

func (h *Handler) LogOutHandler(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:   "RememberSession",
		Value:  "",
		MaxAge: -1,
		Path:   "/",
	})

	http.Redirect(w, r, "/autorization", http.StatusPermanentRedirect)
}

func (h *Handler) SwitchTheme(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only Post Metod", http.StatusBadRequest)
		return
	}

	// var req models.ChangeThemeRequest
	// if err:=json.NewDecoder(r.Body).Decode(&req); err!=nil{
	// 	http.Error(w, "Bad request", http.StatusBadRequest)
	// 	return
	// }

	actual := ""
	sw := "Light"
	cookie, err := r.Cookie("Theme")
	// if err != nil {
	// 	http.Error(w, "Request with bad cookie", http.StatusBadRequest)
	// 	return
	// }
	if err == nil {
		actual = cookie.Value
	}
	if actual == "Light" {
		sw = "Dark"
	}
	http.SetCookie(w, &http.Cookie{
		Name:   "Theme",
		Value:  sw,
		MaxAge: 365 * 24 * 3600,
		Path:   "/",
	})
	json.NewEncoder(w).Encode(map[string]string{
		"Theme":  sw,
		"Status": "success",
	})
	w.Header().Set("Content-Type", "application/json")

}
