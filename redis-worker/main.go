// main.go
package main

import (
	"context"
	"log"
	"time"

	"github.com/go-redis/redis/v8"
)

func main() {
	ctx := context.Background()
	client := redis.NewClient(&redis.Options{
		Addr: "redis:6379",
	})

	for {
		res, err := client.BLPop(ctx, 0*time.Second, "myqueue").Result()
		if err != nil {
			log.Println("error:", err)
			continue
		}
		time.Sleep(5 * time.Second)
		log.Println("processing:", res[1])
	}
}
