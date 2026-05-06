package handlers

import (
	"net/http"
	"time"

	"github.com/conceptcodes/fragment-go/internal/middleware"
	"github.com/conceptcodes/fragment-go/internal/repository"
	"github.com/conceptcodes/fragment-go/views/admin"
	"github.com/rs/zerolog"
	"golang.org/x/crypto/bcrypt"
)

type AdminHandler struct {
	log                 *zerolog.Logger
	adminRepo           repository.AdminRepository
	sessionRepo         repository.SessionRepository
	blockedIPRepo       repository.BlockedIPRepository
	adminAuthMiddleware *middleware.AdminAuthMiddleware
}

func NewAdminHandler(
	log *zerolog.Logger,
	adminRepo repository.AdminRepository,
	sessionRepo repository.SessionRepository,
	blockedIPRepo repository.BlockedIPRepository,
	adminAuthMiddleware *middleware.AdminAuthMiddleware,
) *AdminHandler {
	return &AdminHandler{
		log:                 log,
		adminRepo:           adminRepo,
		sessionRepo:         sessionRepo,
		blockedIPRepo:       blockedIPRepo,
		adminAuthMiddleware: adminAuthMiddleware,
	}
}

func (h *AdminHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		admin.Login("").Render(r.Context(), w)
		return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")

	user, err := h.adminRepo.GetByEmail(email)
	if err != nil {
		h.log.Warn().Str("email", email).Err(err).Msg("Admin login failed: user not found")
		admin.Login("Invalid credentials").Render(r.Context(), w)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		h.log.Warn().Str("email", email).Err(err).Msg("Admin login failed: invalid password")
		admin.Login("Invalid credentials").Render(r.Context(), w)
		return
	}

	sessionToken, err := h.adminAuthMiddleware.CreateSession(user.ID, user.Email)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to create admin session")
		admin.Login("Internal server error").Render(r.Context(), w)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "admin_session",
		Value:    sessionToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		Expires:  time.Now().Add(24 * time.Hour),
	})

	http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther)
}

func (h *AdminHandler) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("admin_session"); err == nil {
		h.adminAuthMiddleware.DeleteSession(cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "admin_session",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
	http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
}

func (h *AdminHandler) DashboardHandler(w http.ResponseWriter, r *http.Request) {
	admin.Dashboard().Render(r.Context(), w)
}

func (h *AdminHandler) UsersHandler(w http.ResponseWriter, r *http.Request) {
	sessions, err := h.sessionRepo.GetAll()
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to fetch sessions")
		http.Error(w, "Failed to fetch sessions", http.StatusInternalServerError)
		return
	}

	admin.Users(sessions).Render(r.Context(), w)
}

func (h *AdminHandler) BanHandler(w http.ResponseWriter, r *http.Request) {
	ip := r.URL.Query().Get("ip")
	if ip == "" {
		http.Error(w, "IP required", http.StatusBadRequest)
		return
	}

	if err := h.blockedIPRepo.Block(ip, "Banned by admin", "admin"); err != nil {
		h.log.Error().Err(err).Str("ip", ip).Msg("Failed to ban IP")
		http.Error(w, "Failed to ban IP", http.StatusInternalServerError)
		return
	}

	if err := h.sessionRepo.DeleteByIP(ip); err != nil {
		h.log.Error().Err(err).Str("ip", ip).Msg("Failed to delete sessions for banned IP")
	}

	w.WriteHeader(http.StatusOK)
}
