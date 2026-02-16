package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateRequest(c *gin.Context) {
	var request Request
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	request.Status = "Новая"
	DB.Create(&request)

	c.JSON(http.StatusOK, request)
}

func GetRequests(c *gin.Context) {
	var requests []Request
	DB.Preload("Client").Find(&requests)
	c.JSON(http.StatusOK, requests)
}

func UpdateStatus(c *gin.Context) {
	id := c.Param("id")
	var request Request

	DB.First(&request, id)

	var body struct {
		Status string
	}

	c.ShouldBindJSON(&body)
	request.Status = body.Status

	DB.Save(&request)
	c.JSON(http.StatusOK, request)
}
