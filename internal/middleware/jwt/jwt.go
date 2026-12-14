package jwt
import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/Yuyu-Xie/ReelFlow/internal/account"
	"github.com/Yuyu-Xie/ReelFlow/internal/auth"
	rediscache "github.com/Yuyu-Xie/ReelFlow/internal/middleware/redis"

	"github.com/gin-gonic/gin"
)

func JWTAuth(accountRepo *account.AccountRepository,cache *rediscache.Client)gin.HandlerFunc{
	return func(c*gin.Context){ 
		authHeader:=c.GetHeader("Authorization")
		if authHeader ==""{
			c.AbortWithStatusJSON(http.StatusUnauthorized,gin.H{"error":"missing authorization header"})
			return
		}

		parts :=strings.SplitN(authHeader," ",2) //按空格分,最多分为2份
		if len(parts) !=2 || !strings.EqualFold(parts[0],"Bearer"){
			c.AbortWithStatusJSON(http.StatusUnauthorized,gin.H{"error":"invalid authorization header"})
			return
		}

		tokenString := parts[1]

		claims,err:=auth.ParseToken(tokenString)
		if err!=nil{
			c.AbortWithStatusJSON(http.StatusUnauthorized,gin.H{"error":"invalid or expired token"})
			return
		}
		check(c,claims,tokenString,accountRepo,cache)
	}
}

func SoftJWTAuth(accountRepo *account.AccountRepository, cache *rediscache.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		//宽松,与JWT区别:这里放行
		if authHeader == "" {
			c.Next()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header"})
			return
		}

		tokenString := parts[1]

		claims, err := auth.ParseToken(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}

		check(c, claims, tokenString, accountRepo, cache)
	}
}

func check(c*gin.Context,claims *auth.Claims,tokenString string,accountRepo *account.AccountRepository,cache *rediscache.Client){
	var key string
	if cache!=nil{
		key = cache.Key("account:%d",claims.AccountID)
		cacheCtx,cancel:=context.WithTimeout(c.Request.Context(),50*time.Millisecond)
		defer cancel()

		//先查redis
		b,err:=cache.GetBytes(cacheCtx,key) //b是当前accountID有效的tokenString
		if err==nil{
			if string(b)!=tokenString{
				c.AbortWithStatusJSON(http.StatusUnauthorized,gin.H{"error":"token has been revoked"})
				return
			}
			c.Set("accountID",claims.AccountID)
			c.Set("username",claims.Username)
			c.Next()
			return
		}
	}

	//redis故障/未启用->查DB
	accountInfo, err := accountRepo.FindByID(c.Request.Context(), claims.AccountID)
	if err != nil || accountInfo.Token == "" || accountInfo.Token != tokenString {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token has been revoked"})
		return
	}

	//cache没配置:cache==nil
	if cache != nil {
		cacheCtx, cancel := context.WithTimeout(c.Request.Context(), 50*time.Millisecond)
		defer cancel()

		if err := cache.SetBytes(cacheCtx, key, []byte(tokenString), 24*time.Hour); err != nil {
			log.Printf("failed to set cache: %v", err)
		}
	}

	//放行
	c.Set("accountID", claims.AccountID)
	c.Set("username", claims.Username)
	c.Next()
}

func GetAccountID(c *gin.Context) (uint, error) {
	uidValue, exists := c.Get("accountID")
	if !exists {
		return 0, errors.New("accountID not found")
	}

	accountID, ok := uidValue.(uint)
	if !ok {
		return 0, errors.New("accountID has invalid type")
	}

	return accountID, nil
}

func GetUsername(c *gin.Context) (string, error) {
	val, exists := c.Get("username")
	if !exists {
		return "", errors.New("username not found")
	}

	username, ok := val.(string)
	if !ok {
		return "", errors.New("username has invalid type")
	}

	return username, nil
}