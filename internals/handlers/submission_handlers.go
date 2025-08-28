package handlers

import (
	"net/http"

	"github.com/CrispyChillies/GO-Gin-Backend-Framework/internals/models"
	"github.com/gin-gonic/gin"
)

var submissions = []models.Submission{
	{ID: 1, UserID: 101, Video: "video1.mp4", Result: "OK"},
	{ID: 2, UserID: 102, Video: "video2.mp4", Result: "Pending"},
}

func GetPulicSubmissions(c *gin.Context) {
	c.JSON(http.StatusOK, submissions)
}

func GetPrivateSubmissions(c *gin.Context) {
	userId := 101
	var userSubs []models.Submission
	for _, s := range submissions {
		if s.UserID == userId {
			userSubs = append(userSubs, s)
		}
	}
	c.JSON(http.StatusOK, userSubs)
}

func CreateSubmission(c *gin.Context) {
	var newSub models.Submission
	if err := c.ShouldBindJSON(&newSub); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	newSub.ID = len(submissions) + 1
	submissions = append(submissions, newSub)
	c.JSON(http.StatusCreated, newSub)
}
