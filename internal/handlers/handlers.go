package handlers

import (
	"URL-shortener/internal/i18n"
	"URL-shortener/internal/models"
	"URL-shortener/internal/service"
	"encoding/json"
	"net/http"
	"os"
	"strings"
)

type Handler struct {
	service     *service.Service
	userService *service.UserService
}

func NewHandler(src *service.Service, userSrc *service.UserService) *Handler {
	return &Handler{
		service:     src,
		userService: userSrc,
	}
}

func (h *Handler) Shorten(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only Post Method, this page not for you", http.StatusInternalServerError)
		return
	}
	if cookie, err := r.Cookie("RememberSession"); err != nil && cookie == nil {
		username, password, hasAuth := r.BasicAuth()
		if !hasAuth {
			w.Header().Set("WWW-Authenticate", `Basic realm="Shortener"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		user, exists := h.userService.FindByEmail(username)
		if !exists || user.PassHash != password {
			w.Header().Set("WWW-Authenticate", `Basic realm="Shortener"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:   "RememberSession",
			Value:  user.Email,
			MaxAge: 60 * 60,
			Path:   "/",
		})
	}

	var req models.ShortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	short, err := h.service.Shorten(req.URL)
	if err != nil {
		http.Error(w, "Error shortener", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content type", "application/json")
	json.NewEncoder(w).Encode(models.ShortenResponse{ShortenUrl: short})
}

func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" {
		return
	}
	short := r.URL.Path[1:]
	long, err := h.service.Expand(short)
	if err != nil {
		http.Error(w, "URl not found", http.StatusNotFound)
		return
	}
	http.Redirect(w, r, long, http.StatusFound)
}

func (h *Handler) HomePage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		h.Redirect(w, r)
		return
	} else {
		ses := ""
		if cookie, err := r.Cookie("RememberSession"); err == nil {
			ses = cookie.Value
		}
		if ses == "" {
			http.Redirect(w, r, "/autorization", http.StatusFound)
		}
	}
	lang := "en"
	if cookie, err := r.Cookie("lang"); err == nil {
		lang = cookie.Value
	}

	transl := i18n.GetAllTranslation(lang)

	htmlBytes, err := os.ReadFile("templates/index.html")
	if err != nil {
		http.Error(w, "Error index.html reading", http.StatusNotFound)
	}

	html := string(htmlBytes)
	html = replace(transl, lang, html)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))

	// htmlPath := filepath.Join("templates", "index.html")

	// file, err := os.Open(htmlPath)
	// if err != nil {
	// 	http.Error(w, "Page not found", http.StatusNotFound)
	// 	return
	// }
	// defer file.Close()

	// w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// io.Copy(w, file)

}

func (h *Handler) TimeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "This method not allowed", http.StatusMethodNotAllowed)
		return
	}

	key := r.URL.Query().Get("key")

	node, err := h.service.ExpandWitnTime(key)
	if err != nil {
		http.Error(w, "Error Expander", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content type", "applcation/json")
	json.NewEncoder(w).Encode(models.ShortenResponseWithTime{LongUrlUrl: node.LongUrl, TimeUrl: node.Time})
}

func replace(transl map[string]string, lang, html string) string {
	translation := map[string]string{
		"{{title}}":       transl["title"],
		"{{placeholder}}": transl["placeholder"],
		"{{button}}":      transl["button"],
		"{{lang}}":        lang,
		"{{logout}}":      transl["logout"],
		"{{theme_light}}": transl["theme_light"],
		"{{theme_dark}}":  transl["theme_dark"],
	}

	for key, value := range translation {
		html = strings.ReplaceAll(html, key, value)
	}
	return html
}

func (h *Handler) ChangeLanguage(w http.ResponseWriter, r *http.Request) {
	lang := r.URL.Query().Get("lang")

	if lang == "" {
		lang = "en"
	}

	http.SetCookie(w, &http.Cookie{
		Name:   "lang",
		Value:  lang,
		MaxAge: 60 * 60,
		Path:   "/",
	})

	http.Redirect(w, r, "/", http.StatusFound)
}
