package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisRepository encapsule les opérations CRUD sur Redis.
type RedisRepository struct {
	client *redis.Client
}

// NewRedisRepository crée un nouveau repository Redis et vérifie la connexion via Ping.
func NewRedisRepository(redisURL string) (*RedisRepository, error) {
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}

	client := redis.NewClient(opt)
	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("impossible de joindre Redis : %v", err)
	}

	return &RedisRepository{client: client}, nil
}

// StoreOTP stocke un code OTP pour un téléphone donné avec une expiration en secondes.
func (r *RedisRepository) StoreOTP(ctx context.Context, phone string, code string, ttl int) error {
	key := fmt.Sprintf("otp:%s", phone)
	return r.client.Set(ctx, key, code, time.Duration(ttl)*time.Second).Err()
}

// GetOTP récupère un code OTP stocké.
// Si la clé est absente (inexistante ou expirée), retourne "" et nil.
func (r *RedisRepository) GetOTP(ctx context.Context, phone string) (string, error) {
	key := fmt.Sprintf("otp:%s", phone)

	val, err := r.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return val, nil
}

// DeleteOTP supprime un code OTP pour un téléphone donné.
func (r *RedisRepository) DeleteOTP(ctx context.Context, phone string) error {
	key := fmt.Sprintf("otp:%s", phone)
	return r.client.Del(ctx, key).Err()
}
