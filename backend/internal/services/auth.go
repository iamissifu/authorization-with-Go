package services

import (
	"task-manager/backend/internal/models"

	"errors"
	"task-manager/backend/internal/utils"
	"time"

	"github.com/gofrs/uuid"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var ErrInvalidCredentials = errors.New("invalid username or password")

type AuthService interface {
	LoginUser(db *gorm.DB, username, password string) (*models.User, error)
	GenerateToken(db *gorm.DB, userID uuid.UUID) (string, string, error)
	RefreshToken(db *gorm.DB, refreshToken string) (string, string, error)
}

type AuthServiceImpl struct {
}

func NewAuthService() *AuthServiceImpl {
	return &AuthServiceImpl{}
}

func VerifyPassword(hashedPassword, plainPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
	return err == nil
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func (s *AuthServiceImpl) LoginUser(db *gorm.DB, username, password string) (*models.User, error) {
	var user models.User
	if err := db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, ErrInvalidCredentials
	}
	if !VerifyPassword(user.Password, password) {
		return nil, ErrInvalidCredentials
	}
	return &user, nil
}

func (s *AuthServiceImpl) GenerateToken(db *gorm.DB, userID uuid.UUID) (string, string, error) {
	jwtSecret := utils.GetEnv("JWT_SECRET", "changeme")
	accessTokenExp := time.Now().Add(time.Hour)

	// Query user's role
	var userRole models.UserRole
	if err := db.Where("user_id = ?", userID).First(&userRole).Error; err != nil {
		return "", "", err
	}
	var role models.Role
	if err := db.Where("id = ?", userRole.RoleID).First(&role).Error; err != nil {
		return "", "", err
	}

	// Query permissions for the role

	type permResult struct {
		Resource string
		Action   string
	}
	var perms []permResult
	if err := db.Table("role_permissions").
		Select("permissions.resource, permissions.action").
		Joins("JOIN permissions ON role_permissions.permission_id = permissions.id").
		Where("role_permissions.role_id = ?", role.ID).
		Scan(&perms).Error; err != nil {
		return "", "", err
	}
	permissions := make([]string, len(perms))
	for i, p := range perms {
		permissions[i] = p.Resource + ":" + p.Action
	}

	claims := jwt.MapClaims{
		"sub":         userID.String(),
		"role":        role.Name,
		"permissions": permissions,
		"exp":         accessTokenExp.Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	accessToken, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		return "", "", err
	}

	refreshTokenUUID := uuid.Must(uuid.NewV4())
	refreshToken := refreshTokenUUID.String()
	refreshTokenExp := time.Now().Add(time.Hour)

	tokenModel := models.Token{
		ID:           uuid.Must(uuid.NewV4()),
		UserId:       userID,
		RefreshToken: refreshTokenUUID,
		ExpiresAt:    refreshTokenExp,
	}
	if err := db.Create(&tokenModel).Error; err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (s *AuthServiceImpl) RefreshToken(db *gorm.DB, refreshToken string) (string, string, error) {
	var tokenModel models.Token
	if err := db.Where("refresh_token = ?", refreshToken).First(&tokenModel).Error; err != nil {
		return "", "", errors.New("invalid refresh token")
	}
	if time.Now().After(tokenModel.ExpiresAt) {
		_ = db.Delete(&tokenModel) // Clean up expired token
		return "", "", errors.New("refresh token expired")
	}

	var user models.User
	if err := db.Where("id = ?", tokenModel.UserId).First(&user).Error; err != nil {
		return "", "", errors.New("user not found")
	}

	// Delete the old refresh token (single-use)
	_ = db.Delete(&tokenModel)

	return s.GenerateToken(db, user.ID)
}
