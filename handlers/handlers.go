package handlers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/TheBraveByte/goapp-tutorial/modules/auth"
	"github.com/TheBraveByte/goapp-tutorial/modules/database"
	"github.com/TheBraveByte/goapp-tutorial/modules/encrypt"
	"github.com/TheBraveByte/goapp-tutorial/modules/model"
)

type GoApp struct {
	DB     database.DBRepo
	Tokens *auth.Tokens
}

func NewGoApp(db database.DBRepo, tokens *auth.Tokens) *GoApp {
	return &GoApp{DB: db, Tokens: tokens}
}

type signUpRequest struct {
	Name       string `json:"name" binding:"required"`
	Email      string `json:"email" binding:"required,email"`
	Password   string `json:"password" binding:"required,min=8"`
	Age        int    `json:"age" binding:"gte=0"`
	Occupation string `json:"occupation"`
}

type signInRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (ga *GoApp) Home(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Welcome to Go App"})
}

func (ga *GoApp) SignUp(ctx *gin.Context) {
	var req signUpRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		reply(ctx, http.StatusBadRequest, "A name, a valid email and a password of at least 8 characters are required")
		return
	}

	hash, err := encrypt.Hash(req.Password)
	if errors.Is(err, encrypt.ErrTooLong) {
		reply(ctx, http.StatusBadRequest, "The password can have at most 72 bytes")
		return
	}
	if err != nil {
		fail(ctx, err)
		return
	}

	now := time.Now().UTC()
	user := &model.User{
		ID:         bson.NewObjectID(),
		Name:       req.Name,
		Email:      strings.ToLower(req.Email),
		Age:        req.Age,
		Password:   hash,
		Occupation: req.Occupation,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	err = ga.DB.InsertUser(ctx.Request.Context(), user)
	if errors.Is(err, database.ErrUserExists) {
		reply(ctx, http.StatusConflict, "This email already has an account")
		return
	}
	if err != nil {
		fail(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{"message": "Registered", "id": user.ID.Hex()})
}

func (ga *GoApp) SignIn(ctx *gin.Context) {
	var req signInRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		reply(ctx, http.StatusBadRequest, "A valid email and a password are required")
		return
	}

	user, err := ga.DB.FindUser(ctx.Request.Context(), strings.ToLower(req.Email))
	if errors.Is(err, database.ErrUserNotFound) {
		reply(ctx, http.StatusUnauthorized, "Wrong email or password")
		return
	}
	if err != nil {
		fail(ctx, err)
		return
	}

	ok, err := encrypt.Verify(req.Password, user.Password)
	if err != nil {
		fail(ctx, err)
		return
	}
	if !ok {
		reply(ctx, http.StatusUnauthorized, "Wrong email or password")
		return
	}

	token, err := ga.Tokens.Generate(user.ID.Hex(), user.Email)
	if err != nil {
		fail(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Signed in", "token": token})
}

func (ga *GoApp) DashBoard(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Welcome to your dashboard", "email": ctx.GetString("email")})
}

func reply(ctx *gin.Context, status int, message string) {
	ctx.JSON(status, gin.H{"message": message})
}

// fail keeps the cause in the log and out of the response.
func fail(ctx *gin.Context, err error) {
	_ = ctx.Error(err)
	reply(ctx, http.StatusInternalServerError, "Something went wrong")
}
