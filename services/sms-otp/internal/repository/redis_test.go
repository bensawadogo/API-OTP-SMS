package repository_test

import (
	"context"
	"os"
	"testing"
	"time"

	"api-otp-sms/services/sms-otp/internal/repository"

	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/require"
)

func getRedisURL() string {
	if v := os.Getenv("REDIS_URL"); v != "" {
		return v
	}
	return "redis://localhost:6379"
}

func newRepo(t *testing.T) *repository.RedisRepository {
	t.Helper()
	repo, err := repository.NewRedisRepository(getRedisURL())
	if err != nil {
		t.Skipf("Redis non disponible — test ignoré: %v", err)
	}
	return repo
}

func repoClient(t *testing.T, redisURL string) *redis.Client {
	t.Helper()
	opt, err := redis.ParseURL(redisURL)
	require.NoError(t, err)
	rdb := redis.NewClient(opt)

	ctx := context.Background()
	require.NoError(t, rdb.Ping(ctx).Err())
	return rdb
}

func cleanupKey(t *testing.T, rdb *redis.Client, phone string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = rdb.Del(ctx, "otp:"+phone).Err()
}

func TestStoreOTP(t *testing.T) {
	phone := "+22670000000"
	repo := newRepo(t)
	rdb := repoClient(t, getRedisURL())
	t.Cleanup(func() { cleanupKey(t, rdb, phone) })

	ctx := context.Background()
	err := repo.StoreOTP(ctx, phone, "123456", 300)
	require.NoError(t, err)
}

func TestGetOTP_Exists(t *testing.T) {
	phone := "+22670000000"
	repo := newRepo(t)
	rdb := repoClient(t, getRedisURL())
	t.Cleanup(func() { cleanupKey(t, rdb, phone) })

	ctx := context.Background()
	require.NoError(t, repo.StoreOTP(ctx, phone, "654321", 300))

	val, err := repo.GetOTP(ctx, phone)
	require.NoError(t, err)
	require.Equal(t, "654321", val)
}

func TestGetOTP_NotExists(t *testing.T) {
	phone := "+22670000000"
	repo := newRepo(t)

	ctx := context.Background()
	val, err := repo.GetOTP(ctx, phone)
	require.NoError(t, err)
	require.Equal(t, "", val)
}

func TestDeleteOTP(t *testing.T) {
	phone := "+22670000000"
	repo := newRepo(t)
	rdb := repoClient(t, getRedisURL())
	t.Cleanup(func() { cleanupKey(t, rdb, phone) })

	ctx := context.Background()
	require.NoError(t, repo.StoreOTP(ctx, phone, "654321", 300))
	require.NoError(t, repo.DeleteOTP(ctx, phone))

	val, err := repo.GetOTP(ctx, phone)
	require.NoError(t, err)
	require.Equal(t, "", val)
}

func TestOTPExpiry(t *testing.T) {
	phone := "+22670000000"
	repo := newRepo(t)
	rdb := repoClient(t, getRedisURL())
	t.Cleanup(func() { cleanupKey(t, rdb, phone) })

	ctx := context.Background()
	require.NoError(t, repo.StoreOTP(ctx, phone, "123456", 1))

	time.Sleep(2 * time.Second)

	val, err := repo.GetOTP(ctx, phone)
	require.NoError(t, err)
	require.Equal(t, "", val)
}
