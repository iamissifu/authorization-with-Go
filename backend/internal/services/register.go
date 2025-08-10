package services

import (
	"errors"
	"task-manager/backend/internal/models"

	"github.com/gofrs/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var ErrDuplicateUsernameOrEmail = errors.New("username or email already exists")

type RegisterService interface {
	RegisterUser(db *gorm.DB, user models.User) error
}

type RegisterServiceImpl struct{}

func NewRegisterService() *RegisterServiceImpl {
	return &RegisterServiceImpl{}
}

func (s *RegisterServiceImpl) RegisterUser(db *gorm.DB, user models.User) error {
	return db.Transaction(func(tx *gorm.DB) error {
		// Check for existing username or email
		var existing models.User
		if err := tx.Where("username = ? OR email = ?", user.Username, user.Email).First(&existing).Error; err == nil {
			return ErrDuplicateUsernameOrEmail
		} else if err != gorm.ErrRecordNotFound {
			return err
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}

		user.ID = uuid.Must(uuid.NewV4())
		user.Password = string(hashedPassword)

		if err := tx.Create(&user).Error; err != nil {
			return err
		}

		// Assign default 'user' role
		var role models.Role
		if err := tx.Where("name = ?", "user").First(&role).Error; err != nil {
			return err
		}
		userRole := models.UserRole{UserID: user.ID, RoleID: role.ID}
		if err := tx.Create(&userRole).Error; err != nil {
			return err
		}

		return nil
	})
}
