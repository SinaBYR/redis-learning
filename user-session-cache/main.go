package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sinabyr/redis-learning/internal"
)

type File struct {
	Users []User `json:"users"`
}

type User struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
}

type Cache struct {
	client *redis.Client
}

func (c *Cache) Store(ctx context.Context, user *User) error {
	bytes, err := json.Marshal(*user)
	if err != nil {
		return err
	}

	err = c.client.Set(
		ctx,
		(*user).ID,
		bytes,
		0,
	).Err()

	if err != nil {
		return err
	}

	return nil
}

func (c *Cache) Retrieve(ctx context.Context, userId string) (*User, error) {
	value, err := c.client.Get(
		ctx,
		userId,
	).Result()

	if err != nil {
		return nil, err
	}

	var user User
	err = json.Unmarshal([]byte(value), &user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func main() {
	ctx := context.Background()

	cache := &Cache{
		client: internal.NewRedisClient(),
	}

	userId := "1"

	user, err := cache.Retrieve(ctx, userId)
	if err != nil {
		if err == redis.Nil {
			fmt.Println("cache miss")
		} else {
			log.Fatalf("Failed to retrieve user: %v", err)
		}
	} else {
		fmt.Println("cache hit")
		fmt.Println(user)
		return
	}

	bytes, err := os.ReadFile("user-session-cache/users.json")
	if err != nil {
		log.Fatalf("Failed to read file: %v", err)
	}

	var file File
	err = json.Unmarshal(bytes, &file)
	if err != nil {
		log.Fatalf("Failed to unmarshal json: %v", err)
	}

	for _, u := range file.Users {
		if u.ID == userId {
			fmt.Println("cache set")
			cache.Store(ctx, &u)
			break
		}
	}

	time.Sleep(2 * time.Second)

	user, err = cache.Retrieve(ctx, userId)
	if err != nil {
		log.Fatalf("Failed to retrieve user: %v", err)
	}

	fmt.Println("cache hit")
	fmt.Println(user)
}
