package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"

	"hiretrack/internal/models"
)

type AuthHandler struct {
	users  *mongo.Collection
	secret []byte
}

func NewAuthHandler(users *mongo.Collection, secret string) *AuthHandler {
	return &AuthHandler{users: users, secret: []byte(secret)}
}

func (h *AuthHandler) Signup(c *gin.Context) {
	var input struct{ Email, Password string }
	if err := c.ShouldBindJSON(&input); err != nil || !validCredentials(input.Email, input.Password) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email and password (at least 8 characters) are required"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create account"})
		return
	}
	result, err := h.users.InsertOne(c, models.User{Email: normalizedEmail(input.Email), Password: string(hash)})
	if mongo.IsDuplicateKeyError(err) {
		c.JSON(http.StatusConflict, gin.H{"error": "email is already registered"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create account"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"token": h.token(result.InsertedID.(bson.ObjectID))})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var input struct{ Email, Password string }
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email and password are required"})
		return
	}
	var user models.User
	err := h.users.FindOne(c, bson.M{"email": normalizedEmail(input.Email)}).Decode(&user)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": h.token(user.ID)})
}

func (h *AuthHandler) token(userID bson.ObjectID) string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": userID.Hex(), "exp": time.Now().Add(24 * time.Hour).Unix()})
	signed, _ := token.SignedString(h.secret)
	return signed
}

func normalizedEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }
func validCredentials(email, password string) bool {
	return strings.Contains(normalizedEmail(email), "@") && len(password) >= 8
}
