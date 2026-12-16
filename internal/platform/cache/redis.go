// Package cache stores permission sets and revoked access-token identifiers.
package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type Redis struct {
	client *redis.Client
	ttl    time.Duration
}

func New(url string, ttl time.Duration) (*Redis, error) {
	options, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("parse redis url: %w", err)
	}
	return &Redis{client: redis.NewClient(options), ttl: ttl}, nil
}

func (c *Redis) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

func (c *Redis) Close() error {
	return c.client.Close()
}

func (c *Redis) GetPermissions(ctx context.Context, tenantID, userID uuid.UUID) ([]string, bool, error) {
	raw, err := c.client.Get(ctx, permissionKey(tenantID, userID)).Result()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var codes []string
	if err := json.Unmarshal([]byte(raw), &codes); err != nil {
		return nil, false, err
	}
	return codes, true, nil
}

func (c *Redis) SetPermissions(ctx context.Context, tenantID, userID uuid.UUID, codes []string) error {
	body, err := json.Marshal(codes)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, permissionKey(tenantID, userID), body, c.ttl).Err()
}

func (c *Redis) InvalidateUsers(ctx context.Context, tenantID uuid.UUID, userIDs []uuid.UUID) error {
	if len(userIDs) == 0 {
		return nil
	}
	keys := make([]string, 0, len(userIDs))
	for _, userID := range userIDs {
		keys = append(keys, permissionKey(tenantID, userID))
	}
	return c.client.Del(ctx, keys...).Err()
}

func (c *Redis) RevokeJTI(ctx context.Context, jti string, ttl time.Duration) error {
	if ttl <= 0 {
		return nil
	}
	return c.client.Set(ctx, revokeKey(jti), "1", ttl).Err()
}

// JTIRevoked reports whether the access token identifier was revoked.
// A Redis failure is returned so authentication can fail closed.
func (c *Redis) JTIRevoked(ctx context.Context, jti string) (bool, error) {
	err := c.client.Get(ctx, revokeKey(jti)).Err()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func permissionKey(tenantID, userID uuid.UUID) string {
	return "perm:" + tenantID.String() + ":" + userID.String()
}

func revokeKey(jti string) string {
	return "revoked:jti:" + jti
}
