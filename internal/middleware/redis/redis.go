package redis

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/Yuyu-Xie/ReelFlow/internal/config"

	redis "github.com/redis/go-redis/v9"
)

type Client struct {
	rdb       *redis.Client //Redis客户端
	KeyPrefix string        //给所有 redis key加前缀,避免冲突
}

const defaultKeyPrefix = "v1:"

// NewClient用现成连接包一层,用于测试
func NewClient(rdb *redis.Client) *Client {
	return &Client{
		rdb:       rdb,
		KeyPrefix: defaultKeyPrefix,
	}
}

// NewFromEnv:读配置,创建连接
func NewFromEnv(cfg *config.RedisConfig) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Host + ":" + strconv.Itoa(cfg.Port), //redis服务器地址
		Password: cfg.Password,
		DB:       cfg.DB, //要选的数据库编号
	})
	return &Client{
		rdb:       rdb,
		KeyPrefix: defaultKeyPrefix,
	}, nil
}

// Clos()
func (c *Client) Close() error {
	if c == nil || c.rdb == nil {
		return nil
	}
	return c.rdb.Close()
}

// Ping
func (c *Client) Ping(ctx context.Context) error {
	if c == nil || c.rdb == nil {
		return errors.New("redis client is nil")
	}
	return c.rdb.Ping(ctx).Err()
}

// Key 拼接redis key的辅助函数:加前缀并格式化
func (c *Client) Key(format string, args ...any) string {
	prefix := ""
	if c != nil {
		prefix = c.KeyPrefix
	}
	return prefix + fmt.Sprintf(format, args...)
}

// Keyf 与 Key 等价,保留以兼容旧调用
func (c *Client) Keyf(format string, args ...any) string {
	return c.Key(format, args...)
}

// IsMiss //判断redis.Nil
func IsMiss(err error) bool {
	return err == redis.Nil
}

//randToken 生成随机令牌,做锁的持有者标识
func randToken(n int)(string,error){
	b:=make([]byte,n)
	if _,err:=rand.Read(b);err!=nil{
		return "",err
	}
	return hex.EncodeToString(b),nil
}
//Lock 加锁
func (c *Client) Lock(ctx context.Context, key string, ttl time.Duration) (token string, ok bool, err error) {
	if c == nil || c.rdb == nil {
		return "", false, nil
	}
	token, err = randToken(16)
	if err != nil {
		return "", false, err
	}
	ok, err = c.rdb.SetNX(ctx, key, token, ttl).Result()
	return token, ok, err
}


//UnLock 解锁
var unlockScript = redis.NewScript(`
if redis.call("GET", KEYS[1]) == ARGV[1] then
  return redis.call("DEL", KEYS[1])
else
  return 0
end
`)

var incrementWithExpireScript = redis.NewScript(`
local count = redis.call("INCR", KEYS[1])
if count == 1 then
  redis.call("PEXPIRE", KEYS[1], ARGV[1])
end
return count
`)

func (c *Client) Unlock(ctx context.Context, key string, token string) error {
	if c == nil || c.rdb == nil {
		return nil
	}
	_, err := unlockScript.Run(ctx, c.rdb, []string{key}, token).Result()
	return err
}
//IncrementWithExpire 自增计数器
func (c *Client) IncrementWithExpire(ctx context.Context, key string, expire time.Duration) (int64, error) {
	if c == nil || c.rdb == nil {
		return 0, nil
	}
	return incrementWithExpireScript.Run(
		ctx,
		c.rdb,
		[]string{key},
		expire.Milliseconds(),
	).Int64()
}
