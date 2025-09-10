package handlers

import (
	"log"
	"net/http"
	"time"

	"registration/pkg/token"
	"registration/storage"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	jwtManager *token.JWTManager
	storage    storage.StorageI
}

// constructor
func NewAuthHandler(jwtManager *token.JWTManager, storage storage.StorageI) *AuthHandler {
	return &AuthHandler{
		jwtManager: jwtManager,
		storage:    storage}
}

// request struct
type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// POST /login
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.storage.GetUser().GetByEmail(c.Request.Context(), req.Email)
	if err != nil {
		log.Println("failed get userData by email for login:", err)
		c.JSON(500, gin.H{"error:":"Invalid email or password"})
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		log.Println("invalid password to compire:", err)
		c.JSON(400, gin.H{"error":"Invalid email or password"})
		return
	}

	userID := user.AccountId

	// Access va Refresh token yaratish
	accessToken, err := h.jwtManager.GenerateAccessToken(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not generate access token"})
		return
	}

	refreshToken, err := h.jwtManager.GenerateRefreshToken(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not generate refresh token"})
		return
	}

	// Refresh tokenni cookie orqali jo‘natish
	c.SetCookie(
		"refresh_token",
		refreshToken,
		int((7 * 24 * time.Hour).Seconds()), // cookie muddati refresh token muddati
		"/",
		"",
		true, // Secure: faqat HTTPS da ishlaydi
		true, // HttpOnly: faqat server ko‘ra oladi
	)

	// JSON javob
	c.JSON(http.StatusOK, gin.H{
		"access_token": accessToken,
		"expires_in":   h.jwtManager.AccessExpirySeconds(),
	})
}

// POST /refresh
func (h *AuthHandler) Refresh(c *gin.Context) {
	// Cookie dan refresh tokenni olish
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "refresh token not found"})
		return
	}

	// Refresh token verify qilish
	claims, err := h.jwtManager.Verify(refreshToken, "refresh")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh token"})
		return
	}

	userID, ok := claims["user_id"].(string)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
		return
	}

	// Yangi access token berish
	newAccessToken, err := h.jwtManager.GenerateAccessToken(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not generate access token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token": newAccessToken,
		"expires_in":   h.jwtManager.AccessExpirySeconds(),
	})
}

// Verify god toqim
func (h *AuthHandler) Verify(c *gin.Context) {
	// Header’dan token olish
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing Authorization header"})
		return
	}

	// "Bearer " prefixini olib tashlash
	tokenStr := ""
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		tokenStr = authHeader[7:]
	} else {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid Authorization header"})
		return
	}

	// Tokenni tekshirish
	claims, err := h.jwtManager.Verify(tokenStr, "access")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
		return
	}

	// Foydalanuvchi ID ni olish
	userID, ok := claims["user_id"].(string)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token payload"})
		return
	}

	// Javob qaytarish
	c.JSON(http.StatusOK, gin.H{
		"message": "token is valid",
		"user_id": userID,
	})
}
