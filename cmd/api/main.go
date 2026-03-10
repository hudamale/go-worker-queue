package main

import (
	"go-worker-queue/internal/queue"
	"go-worker-queue/pkg/redis"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {

	rdb := redis.Connect()

	q := queue.RedisQueue{Client: rdb}

	r := gin.Default()

	r.POST("/jobs/email", func(c *gin.Context) {

		payload := `{"email":"test@test.com"}`

		err := q.Push("email_jobs", payload)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "job queued"})
	})

	r.Run(":8080")
}
