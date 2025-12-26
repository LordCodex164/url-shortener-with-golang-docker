package utils

import (
	"fmt"
	"os"
	"context"
	"github.com/redis/go-redis/v9"
	"log"
)


func NewRedisClient () (*redis.Client, error) {

	val := os.Getenv("REDIS_HOST")

    log.Println("val>>", val)

	if val == "" {
		val = "localhost:6379"
	}

	
	rdb := redis.NewClient(&redis.Options{
		Addr:    val,
		Password: "", // no password
		DB:       0,  // use default DB
		Protocol: 2,
	})

	return rdb, nil
}

func SetKeyValue(ctx *context.Context, rdb *redis.Client, key string, value string, ttl int) string {
	fmt.Println("rbd>>", rdb)
	// We set the key value pair in Redis, we use the context defined in main by reference and a TTL of 0 (no expiration) 
	fmt.Println("Setting key", key, "to", value, "in Redis")
	rdb.Set(*ctx, key, value, 0)
	fmt.Println("The key", key, "has been set to", value, "successfully")

	return key

}

func GetLongUrl (ctx *context.Context, rdb *redis.Client, key string) (string, error) {
	val, err := rdb.Get(*ctx, key).Result()

	log.Println("val>>2", val)

	if err != nil {
		panic(err)
	}
	return val, nil
}