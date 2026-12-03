package redis

import (
	"context"
	"errors"
	"time"
)

// GetBytes 从redis读取一个key的值,并以[]byte形式返回
func (c *Client) GetBytes(ctx context.Context, key string) ([]byte, error) {
	if c == nil || c.rdb == nil {
		return nil, errors.New("redis client is nil")
	}
	return c.rdb.Get(ctx, c.Key(key)).Bytes()
}

// SetBytes 把字节切片作为值写入redis,并可选设置过期时间
func (c *Client) SetBytes(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	if c == nil || c.rdb == nil {
		return errors.New("redis client is nil")
	}
	return c.rdb.Set(ctx, c.Key(key), value, ttl).Err()
}

// Del 删除单个key
func (c *Client) Del(ctx context.Context, key string) error {
	if c == nil || c.rdb == nil {
		return errors.New("redis client is nil")
	}
	return c.rdb.Del(ctx, c.Key(key)).Err()
}

//DelByPattern
//MGet
