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
	return c.rdb.Get(ctx, key).Bytes()
}

// SetBytes 把字节切片作为值写入redis,并可选设置过期时间
func (c *Client) SetBytes(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	if c == nil || c.rdb == nil {
		return errors.New("redis client is nil")
	}
	return c.rdb.Set(ctx, key, value, ttl).Err()
}

// Del 删除单个key
func (c *Client) Del(ctx context.Context, key string) error {
	if c == nil || c.rdb == nil {
		return errors.New("redis client is nil")
	}
	return c.rdb.Del(ctx, key).Err()
}

//DelByPattern-按通配符模式批量删除rediskey
func (c*Client) DelByPattern(ctx context.Context,pattern string) error{
	if c==nil ||c.rdb==nil{
		return nil
	}
	iter:=c.rdb.Scan(ctx,0,pattern,0).Iterator()
	for iter.Next(ctx){
		_=c.rdb.Del(ctx,iter.Val())
	}
	return iter.Err()
}

//MGet-批量读取封装
func (c*Client) MGet(cacheCtx context.Context, cacheKeys...string)([]interface{},error){
	if c==nil || c.rdb==nil{
		return nil,errors.New("redis client not initialized")
	}
	return c.rdb.MGet(cacheCtx,cacheKeys...).Result()
}