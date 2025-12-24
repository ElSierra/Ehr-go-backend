package handlers

import (
	"backend/internal/auth"
	"backend/internal/middleware"
	"backend/internal/permission"
	"backend/internal/store"
	"backend/internal/util"
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type RegisterUserRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
	Gender   string `json:"gender" validate:"required,oneof=male female other"`
	Role    string `json:"role" validate:"required,oneof=doctor nurse admin"`
}
type LoginUserRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

func (h Handler) RegisterUser(w http.ResponseWriter, r *http.Request) {

	newUser := RegisterUserRequest{}
	err := json.NewDecoder(r.Body).Decode(&newUser)

	if err != nil {
		util.SendErrorMessage(w, http.StatusBadRequest, err.Error())
		return
	}
	err = h.Validate.Struct(newUser)
	if err != nil {
		util.SendErrorMessage(w, http.StatusBadRequest, err.Error())
		return
	}

	user := auth.User{
		Email: newUser.Email,
	}
	err = user.PasswordHash.Set(newUser.Password)
	if err != nil {
		util.SendErrorMessage(w, http.StatusBadRequest, err.Error())
		return
	}
	userParams := store.CreateUserParams{
		Email: user.Email,
		Gender: store.NullGenderType{
			GenderType: store.GenderType(newUser.Gender),
			Valid:      true,
		},
		PasswordHash: user.GetHashedPassword(),
		Role:       store.UserRole(newUser.Role),
	}

	id, err := h.Service.Repo.CreateUser(r.Context(), userParams)

	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}
	util.SendSuccessResponse(w, "created user", util.Response{
		"userId": id,
	}, http.StatusCreated)

}

func (h Handler) LoginUser(w http.ResponseWriter, r *http.Request) {
	var userRequest LoginUserRequest

	err := json.NewDecoder(r.Body).Decode(&userRequest)

	if err != nil {
		util.SendErrorMessage(w, http.StatusBadRequest, err.Error())
		return
	}
	err = h.Validate.Struct(userRequest)

	if err != nil {

		util.SendErrorMessage(w, http.StatusBadRequest, err.Error())
		return
	}

	userFromDb, err := h.Service.Repo.GetUser(r.Context(), userRequest.Email)
	h.Logger.Println(userFromDb)
	if err != nil {
		if err == sql.ErrNoRows {
			util.SendErrorMessage(w, http.StatusNotFound, "user not found")
			return
		}
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}
	authUser := auth.User{
		Email: userFromDb.Email,
		Role:  permission.Admin,
		ID:    userFromDb.ID,
	}
	authUser.SetHashedPassword(userFromDb.PasswordHash)
	validated, err := authUser.PasswordHash.Matches(userRequest.Password)
	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !validated {
		util.SendErrorMessage(w, http.StatusBadRequest, "email or password incorrect")
		return
	}
	accessToken, errAccess := authUser.CreateAccessToken()
	refreshToken, errRefresh := authUser.CreateRefreshToken()

	if errAccess != nil || errRefresh != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, errAccess.Error())
		return
	}
	token, err := h.Service.Repo.InsertAccessToken(r.Context(), store.InsertAccessTokenParams{
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
		UserID:    uuid.NullUUID{UUID: userFromDb.ID, Valid: true},
		Token:     refreshToken,
	})
	h.Logger.Println(err)
	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}
	util.SendSuccessResponse(w, "Logged in", util.Response{
		"accessToken":  accessToken,
		"refreshToken": token.Token,
	}, http.StatusOK)
}

func (h Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r)

	userFromDb, err := h.Service.Repo.GetUser(r.Context(), user.Email)

	if err != nil {
		//check if no rows
		if err == sql.ErrNoRows {
			util.SendErrorMessage(w, http.StatusNotFound, "user not found")
			return
		}
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}
	util.SendSuccessResponse(w, "user fetched", util.Response{
		"id":     userFromDb.ID,
		"email":  userFromDb.Email,
		"gender": userFromDb.Gender,
		"role":   userFromDb.Role,
	}, http.StatusOK)

}

func (h Handler) GetAuditLog(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r)

	logs, err := h.Service.Repo.GetAuditLog(r.Context(), user.User.ID)
	if err != nil {
		util.SendErrorMessage(w, http.StatusInternalServerError, err.Error())
		return
	}
	var response []util.Response
	for _, logEntry := range logs {
		response = append(response, util.Response{
			"action":      logEntry.Action,
			"entityType":  logEntry.EntityType,
			"entityId":    logEntry.EntityID,
			"timestamp":   logEntry.Timestamp,
			"createdAt":   logEntry.CreatedAt,
		})
	}
	util.SendSuccessResponse(w, "audit log fetched", util.Response{
		"logs": response,
	}, http.StatusOK)
}
