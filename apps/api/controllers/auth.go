package controllers

import (
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"podcastapp/api/database"
	"podcastapp/api/mail"
	"podcastapp/api/middleware"
	"podcastapp/api/models"
	"podcastapp/api/security"
)

const (
	longSession  = 90 * 24 * time.Hour
	shortSession = 12 * time.Hour

	emailResetLifetime = time.Hour
)

var (
	errAlreadySetUp = errors.New("already set up")
	usernamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{2,31}$`)
)

type sessionRequest struct {
	DeviceName string `json:"device_name" binding:"max=100"`
	RememberMe bool   `json:"remember_me"`
	// Native apps set this to get a token back instead of a cookie.
	UseToken bool `json:"use_token"`
}

type sessionResponse struct {
	Token string      `json:"token,omitempty"`
	User  models.User `json:"user"`
}

type authOptions struct {
	EmailResetEnabled bool `json:"email_reset_enabled"`
}

// @Tags auth
// @Router /auth/options [get]
// @Success 200 {object} controllers.authOptions
func (ctl *Controller) GetAuthOptions(c *gin.Context) {
	c.JSON(http.StatusOK, authOptions{EmailResetEnabled: ctl.cfg.SMTP.Enabled()})
}

type signInRequest struct {
	Login    string `json:"login" binding:"required,max=254"` // username or email
	Password string `json:"password" binding:"required,max=128"`
	sessionRequest
}

// @Tags auth
// @Router /auth/sign-in [post]
// @Param request body controllers.signInRequest true "Request body"
// @Success 200 {object} controllers.sessionResponse
func (ctl *Controller) PostSignIn(c *gin.Context) {
	var req signInRequest
	if !bind(c, &req) {
		return
	}

	user, err := findByLogin(ctl.db, req.Login)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		middleware.AbortInternal(c, "sign in", err)
		return
	}
	// The hash is empty if there's no such user, which never matches.
	if !security.CheckPassword(user.PasswordHash, req.Password) {
		middleware.Abort(c, http.StatusUnauthorized, "Incorrect username or password")
		return
	}
	ctl.startSession(c, http.StatusOK, user, req.sessionRequest)
}

type signUpRequest struct {
	Token    string `json:"token" binding:"required"`
	Username string `json:"username" binding:"required"`
	Email    string `json:"email"`
	Password string `json:"password" binding:"required,min=8,max=128"`
	sessionRequest
}

// @Tags auth
// @Summary Create an account from an invite or setup link
// @Router /auth/sign-up [post]
// @Param request body controllers.signUpRequest true "Request body"
// @Success 201 {object} controllers.sessionResponse
func (ctl *Controller) PostSignUp(c *gin.Context) {
	var req signUpRequest
	if !bind(c, &req) {
		return
	}
	username := strings.ToLower(strings.TrimSpace(req.Username))
	if !usernamePattern.MatchString(username) {
		middleware.Abort(c, http.StatusUnprocessableEntity,
			"Usernames must be 3 to 32 letters, numbers, dots, dashes, or underscores")
		return
	}
	email, ok := parseEmail(req.Email)
	if !ok {
		middleware.Abort(c, http.StatusUnprocessableEntity, "Email is invalid")
		return
	}

	user := models.User{
		UserID:       uuid.NewString(),
		Username:     username,
		Email:        email,
		PasswordHash: security.HashPassword(req.Password),
		CreatedAt:    database.Now(),
	}
	err := ctl.db.Transaction(func(tx *gorm.DB) error {
		link, err := security.UseLink(tx, req.Token, models.LinkInvite, models.LinkSetup)
		if err != nil {
			return err
		}
		if link.Kind == models.LinkSetup {
			var count int64
			if err := tx.Model(&models.User{}).Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				return errAlreadySetUp
			}
			user.IsAdmin = true
		}
		return tx.Create(&user).Error
	})
	switch {
	case errors.Is(err, security.ErrInvalidLink), errors.Is(err, errAlreadySetUp):
		middleware.Abort(c, http.StatusForbidden, "This link is invalid or has expired")
	case errors.Is(err, gorm.ErrDuplicatedKey):
		middleware.Abort(c, http.StatusConflict, "That username or email is already in use")
	case err != nil:
		middleware.AbortInternal(c, "create account", err)
	default:
		ctl.startSession(c, http.StatusCreated, user, req.sessionRequest)
	}
}

// @Tags auth
// @Router /auth/sign-out [post]
// @Success 204
func (ctl *Controller) PostSignOut(c *gin.Context) {
	if err := ctl.db.Delete(middleware.GetSession(c)).Error; err != nil {
		middleware.AbortInternal(c, "sign out", err)
		return
	}
	middleware.SetSessionCookie(c, "", -time.Second, ctl.cfg.UsesTLS())
	c.Status(http.StatusNoContent)
}

type resetPasswordRequest struct {
	Login string `json:"login" binding:"required,max=254"`
}

// @Tags auth
// @Summary Email a password reset link
// @Description Succeeds even if there's no such account, so it can't be used to find out who has one.
// @Router /auth/reset-password [post]
// @Param request body controllers.resetPasswordRequest true "Request body"
// @Success 204
func (ctl *Controller) PostResetPassword(c *gin.Context) {
	var req resetPasswordRequest
	if !bind(c, &req) {
		return
	}
	if !ctl.cfg.SMTP.Enabled() {
		middleware.Abort(c, http.StatusNotImplemented, "Email isn't set up. Ask your admin for a reset link.")
		return
	}
	// Runs in the background so the response time doesn't reveal anything.
	go func() {
		if err := ctl.emailResetLink(req.Login); err != nil {
			log.Printf("Failed to email reset link: %v", err)
		}
	}()
	c.Status(http.StatusNoContent)
}

func (ctl *Controller) emailResetLink(login string) error {
	var user models.User
	var link string
	// In a transaction so that the email can't change before the link exists.
	err := ctl.db.Transaction(func(tx *gorm.DB) (err error) {
		if user, err = findByLogin(tx, login); err != nil || user.Email == nil {
			return err
		}
		link, err = security.CreateLink(tx, ctl.cfg.PublicURL, models.LinkReset, &user.UserID, emailResetLifetime)
		return err
	})
	if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && user.Email == nil) {
		return nil
	}
	if err != nil {
		return err
	}
	return mail.Send(ctl.cfg.SMTP, *user.Email, "Reset your password",
		"Hi "+user.Username+",\n\nUse this link to choose a new password. It works once and expires in an hour.\n\n"+
			link+"\n\nIf you didn't ask for this, you can ignore this email.")
}

type resetPasswordConfirmRequest struct {
	Token    string `json:"token" binding:"required"`
	Password string `json:"password" binding:"required,min=8,max=128"`
}

// @Tags auth
// @Summary Choose a new password from a reset link
// @Router /auth/reset-password/confirm [post]
// @Param request body controllers.resetPasswordConfirmRequest true "Request body"
// @Success 204
func (ctl *Controller) PostResetPasswordConfirm(c *gin.Context) {
	var req resetPasswordConfirmRequest
	if !bind(c, &req) {
		return
	}
	hash := security.HashPassword(req.Password)
	err := ctl.db.Transaction(func(tx *gorm.DB) error {
		link, err := security.UseLink(tx, req.Token, models.LinkReset)
		if err != nil {
			return err
		}
		return setPassword(tx, *link.UserID, hash, "")
	})
	if errors.Is(err, security.ErrInvalidLink) {
		middleware.Abort(c, http.StatusForbidden, "This link is invalid or has expired")
		return
	}
	if err != nil {
		middleware.AbortInternal(c, "reset password", err)
		return
	}
	c.Status(http.StatusNoContent)
}

// setPassword also signs out every other session and cancels any reset links.
func setPassword(tx *gorm.DB, userID, hash, keepSessionID string) error {
	if err := tx.Model(&models.User{}).Where("user_id = ?", userID).Update("password_hash", hash).Error; err != nil {
		return err
	}
	if err := tx.Delete(&models.Session{}, "user_id = ? AND session_id <> ?", userID, keepSessionID).Error; err != nil {
		return err
	}
	return tx.Delete(&models.Link{}, "user_id = ?", userID).Error
}

func findByLogin(db *gorm.DB, login string) (user models.User, err error) {
	login = strings.ToLower(strings.TrimSpace(login))
	// Usernames can't contain "@", so this never matches two people.
	err = db.First(&user, "username = ? OR email = ?", login, login).Error
	return
}

func (ctl *Controller) startSession(c *gin.Context, code int, user models.User, req sessionRequest) {
	lifetime := shortSession
	if req.RememberMe || req.UseToken {
		lifetime = longSession
	}
	token := security.NewToken()
	now := database.Now()
	session := models.Session{
		SessionID:       uuid.NewString(),
		UserID:          user.UserID,
		TokenHash:       security.HashToken(token),
		DeviceName:      req.DeviceName,
		LifetimeSeconds: int64(lifetime.Seconds()),
		CreatedAt:       now,
		LastUsedAt:      now,
		ExpiresAt:       now.Add(lifetime),
	}
	if err := ctl.db.Omit("User").Create(&session).Error; err != nil {
		middleware.AbortInternal(c, "start session", err)
		return
	}

	res := sessionResponse{User: user}
	if req.UseToken {
		res.Token = token
	} else {
		middleware.SetSessionCookie(c, token, lifetime, ctl.cfg.UsesTLS())
	}
	c.JSON(code, res)
}
