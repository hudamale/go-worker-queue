package main

import (
	"context"
	"fmt"
	"go-worker-queue/pkg/redis"
)

func main() {

	rdb := redis.Connect()

	ctx := context.Background()

	err := rdb.LPush(ctx, "email_jobs", "email_job_user_1").Err()

	if err != nil {
		panic(err)
	}

	fmt.Println("Job enviado")
}
