package main

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func performTask(ctx context.Context, rdb *redis.Client) {

	// need to fetch from db first and then bulk upload
	//
	res, err := rdb.XAdd(ctx, &redis.XAddArgs{
		Stream: "uptime:website",
		Values: map[string]string{
			"id":  "5",
			"url": "www.substack.com",
		},
	}).Result()

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("published")
	}
}

func startScheduler(ctx context.Context, rdb *redis.Client) {

	performTask(ctx, rdb)
	ticker := time.NewTicker(2 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			performTask(ctx, rdb)
		case <-ctx.Done():
			fmt.Println("scheduler stopping")
			return
		}
	}
}

func main() {

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	rdb := redis.NewClient(&redis.Options{
		Password: "", // no password
		DB:       0,  // use default DB
		Protocol: 2,
	})
	defer rdb.Close()

	startScheduler(ctx, rdb)
}
