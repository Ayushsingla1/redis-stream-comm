package main

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type Website struct {
	id  string
	url string
}

func main() {

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	rdb := redis.NewClient(&redis.Options{
		Password: "",
		DB:       0,
		Protocol: 2,
	})
	defer rdb.Close()

	for {
		if ctx.Err() != nil {
			return
		}

		res, err := rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    "india",
			Consumer: "india-1",
			Count:    10,
			Streams:  []string{"uptime:website", ">"},
		}).Result()

		if err != nil {
			panic(err)
		} else {
			items := res[0].Messages

			var websites []Website
			for _, item := range items {
				web := Website{
					id:  item.Values["id"].(string),
					url: item.Values["url"].(string),
				}
				websites = append(websites, web)
			}

			fmt.Println(websites)
		}
	}
}
