package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"hiretrack/internal/models"
)

type ApplicationHandler struct{ applications *mongo.Collection }

func NewApplicationHandler(applications *mongo.Collection) *ApplicationHandler {
	return &ApplicationHandler{applications: applications}
}

func (h *ApplicationHandler) Create(c *gin.Context) {
	var input struct{ Company, Position, Status, ApplicationDate string }
	if err := c.ShouldBindJSON(&input); err != nil || strings.TrimSpace(input.Company) == "" || strings.TrimSpace(input.Position) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "company and position are required"})
		return
	}
	status := input.Status
	if strings.TrimSpace(status) == "" {
		status = "applied"
	}
	status, valid := models.NormalizeStatus(status)
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}
	applicationDate := strings.TrimSpace(input.ApplicationDate)
	if _, err := time.Parse("2006-01-02", applicationDate); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "valid application date is required"})
		return
	}
	now := time.Now().UTC()
	application := models.Application{UserID: c.MustGet("userID").(bson.ObjectID), Company: strings.TrimSpace(input.Company), Position: strings.TrimSpace(input.Position), Status: status, ApplicationDate: applicationDate, CreatedAt: now, UpdatedAt: now}
	result, err := h.applications.InsertOne(c, application)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create application"})
		return
	}
	application.ID = result.InsertedID.(bson.ObjectID)
	c.JSON(http.StatusCreated, application)
}

func (h *ApplicationHandler) Update(c *gin.Context) {
	id, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid application id"})
		return
	}
	var input struct{ Company, Position, Status, ApplicationDate string }
	if err := c.ShouldBindJSON(&input); err != nil || strings.TrimSpace(input.Company) == "" || strings.TrimSpace(input.Position) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "company and position are required"})
		return
	}
	status, valid := models.NormalizeStatus(input.Status)
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}
	applicationDate := strings.TrimSpace(input.ApplicationDate)
	if _, err := time.Parse("2006-01-02", applicationDate); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "valid application date is required"})
		return
	}
	updates := bson.M{"company": strings.TrimSpace(input.Company), "position": strings.TrimSpace(input.Position), "status": status, "application_date": applicationDate, "updated_at": time.Now().UTC()}
	result, err := h.applications.UpdateOne(c, bson.M{"_id": id, "user_id": c.MustGet("userID").(bson.ObjectID)}, bson.M{"$set": updates})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update application"})
		return
	}
	if result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "application not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id.Hex(), "company": updates["company"], "position": updates["position"], "status": status, "applicationDate": applicationDate})
}

func (h *ApplicationHandler) List(c *gin.Context) {
	cursor, err := h.applications.Find(c, bson.M{"user_id": c.MustGet("userID").(bson.ObjectID)}, options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load applications"})
		return
	}
	defer cursor.Close(c)
	applications := []models.Application{}
	if err := cursor.All(c, &applications); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load applications"})
		return
	}
	c.JSON(http.StatusOK, applications)
}

func (h *ApplicationHandler) UpdateStatus(c *gin.Context) {
	id, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid application id"})
		return
	}
	var input struct{ Status string }
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}
	status, valid := models.NormalizeStatus(input.Status)
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}
	result, err := h.applications.UpdateOne(c, bson.M{"_id": id, "user_id": c.MustGet("userID").(bson.ObjectID)}, bson.M{"$set": bson.M{"status": status, "updated_at": time.Now().UTC()}})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update application"})
		return
	}
	if result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "application not found"})
		return
	}
	c.Status(http.StatusNoContent)
}
