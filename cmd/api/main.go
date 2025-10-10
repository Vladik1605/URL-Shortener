package main

import (
	"URL-shortener/internal/handlers"
	"URL-shortener/internal/i18n"
	"URL-shortener/internal/service"
	"URL-shortener/internal/storage"
	"log"
	"net/http"
	"net/http/pprof"
	"os"
)

func enableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

func main() {

	httpsPort:=getEnv("HTTPS_PORT", "443")
	apiPort:=getEnv("API_PORT", "8081")


	if err := i18n.LoadTranslation(); err != nil {
		log.Fatal("Failed to load translations:", err)
	}
	store := storage.NewUrlMamory()
	userStorage := storage.NewUserStorage()
	if err := userStorage.Load(); err != nil {
		log.Fatal("Failed to load users:", err)
	}
	svc := service.NewService("https://localhost:"+httpsPort, store)
	userSrc := service.NewUserService(userStorage)
	handler := handlers.NewHandler(svc, userSrc)

	r := http.NewServeMux()

	r.HandleFunc("/", enableCORS(handler.HomePage))
	r.HandleFunc("/change-language", handler.ChangeLanguage)
	r.HandleFunc("/api/v1/shorten", handler.Shorten)
	r.HandleFunc("/autorization", handler.AutorizationHander)
	r.HandleFunc("/register", handler.RegisterHander)
	r.HandleFunc("/login", handler.LoginHander)
	r.HandleFunc("/logout", handler.LogOutHandler)
	r.HandleFunc("/api/theme/toggle", handler.SwitchTheme)

	r.HandleFunc("/debug/pprof/", pprof.Index)
	r.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	r.HandleFunc("/debug/pprof/profile", pprof.Profile)
	r.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	r.HandleFunc("/debug/pprof/trace", pprof.Trace)

	ApiRouter := http.NewServeMux()
	ApiRouter.HandleFunc("/api/v1/info", enableCORS(handler.TimeHandler))
	go func() {
		http.ListenAndServe(":"+apiPort, ApiRouter)
	}()
	//http.HandleFunc("/", enableCORS(handler.Redirect))

	log.Println("Server starting on :"+httpsPort+"...")
	log.Fatal(http.ListenAndServeTLS(":"+httpsPort, "cert.pem", "key.pem", r))
}



func getEnv(env, defaultVal string) string{
	if v:=os.Getenv(env); v!=""{
		return v
	}
	return defaultVal
}