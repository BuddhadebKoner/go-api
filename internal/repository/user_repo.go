package repository

import (
	"fmt"

	"buddhadeb/goapi/internal/models"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// create user
func (r *UserRepository) Create(user *models.User) (*models.User, error) {
	result := r.db.Create(user)
	return user, result.Error
}

// get all users
func (r *UserRepository) FindAll() ([]models.User, error) {
	users := make([]models.User, 0)
	result := r.db.Find(&users)
	return users, result.Error
}

// get user by id
func (r *UserRepository) FindByID(id uint) (*models.User, error) {
	var user models.User
	result := r.db.First(&user, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

// FindByEmail 
func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	result := r.db.Where("email = ?", email).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

func repository(db *gorm.DB) {
	userRepo := NewUserRepository(db)
	user, err := userRepo.Create(&models.User{Name: "test", Email: "a@a.com"})
	fmt.Println(user, err)

	users, _ := userRepo.FindAll()
	fmt.Println("count:", len(users))
}
