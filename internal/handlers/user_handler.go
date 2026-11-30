package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"buddhadeb/goapi/internal/models"
	"buddhadeb/goapi/internal/repository"
	"buddhadeb/goapi/pkg/utils"

	"github.com/go-chi/chi/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserHandler struct {
	userRepo *repository.UserRepository
}

func NewUserHandler(userRepo *repository.UserRepository) *UserHandler {
	return &UserHandler{userRepo: userRepo}
}

// get all users
func (h *UserHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	users, err := h.userRepo.FindAll()
	if err != nil {
		log.Printf("failed to get users: %v", err)
		writeErrorResponse(w, http.StatusInternalServerError, "failed to get users")
		return
	}

	writeResponse(w, http.StatusOK, "success", "users retrieved successfully", users)
}

// get user by id
func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, strconv.IntSize)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "invalid user id")
		return
	}

	user, err := h.userRepo.FindByID(uint(id))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeErrorResponse(w, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		log.Printf("failed to get user: %v", err)
		writeErrorResponse(w, http.StatusInternalServerError, "failed to get user")
		return
	}

	writeResponse(w, http.StatusOK, "success", "user retrieved successfully", user)
}

// create user
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	hashed, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	fmt.Println(string(hashed)) // see the hash

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	input.Name = strings.TrimSpace(input.Name)
	input.Email = strings.TrimSpace(input.Email)
	if input.Name == "" || input.Email == "" {
		writeErrorResponse(w, http.StatusBadRequest, "name and email are required")
		return
	}

	// check allredy exists user or not
	_, err := h.userRepo.FindByEmail(input.Email)
	if err == nil {
		writeErrorResponse(w, http.StatusConflict, "user already exists")
		return
	}

	user, err := h.userRepo.Create(&models.User{Name: input.Name, Email: input.Email, Password: string(hashed)})
	if err != nil {
		log.Printf("failed to create user: %v", err)
		writeErrorResponse(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	writeResponse(w, http.StatusCreated, "success", "user created successfully", user)
}

func writeResponse(w http.ResponseWriter, statusCode int, status, msg string, data any) {
	if err := utils.WriteResponse(w, statusCode, status, msg, data); err != nil {
		log.Printf("failed to write API response: %v", err)
	}
}

func writeErrorResponse(w http.ResponseWriter, statusCode int, msg string) {
	if err := utils.WriteErrorResponse(w, statusCode, msg); err != nil {
		log.Printf("failed to write API error response: %v", err)
	}
}
