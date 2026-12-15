package social

import (
	"net/http"


	"github.com/Yuyu-Xie/ReelFlow/internal/account"
	"github.com/Yuyu-Xie/ReelFlow/internal/apierror"
	"github.com/Yuyu-Xie/ReelFlow/internal/middleware/jwt"

	"github.com/gin-gonic/gin"
)

type SocialHandler struct {
	service *SocialService
}

func NewSocialHandler(service *SocialService) *SocialHandler {
	return &SocialHandler{service: service}
}

//关注
func(h*SocialHandler)Follow(c*gin.Context){
	//绑定到结构体
	var req FollowRequest
	if err:=c.ShouldBindJSON(&req);err!=nil{
		c.JSON(apierror.ClassifyHTTPStatus(err), gin.H{"error": err.Error()})
		return
	}
	if req.VloggerID <=0{
		c.JSON(http.StatusBadRequest,gin.H{"error":"invalid vlogger_id"})
		return
	}
	//获取FollowerID
	FollowerID,err:=jwt.GetAccountID(c)
	if err!=nil{
		c.JSON(http.StatusUnauthorized,gin.H{"error":err.Error()})
		return
	}
	//创建social事件
	social:=&Social{
		FollowerID:FollowerID,
		VloggerID: req.VloggerID,
	}
	//关注
	if err:=h.service.Follow(c.Request.Context(),social);err!=nil{
		c.JSON(apierror.ClassifyHTTPStatus(err),gin.H{"error":err.Error()})
		return
	}
	c.JSON(http.StatusOK,gin.H{"message":"followed"})
}

//取关
func (h*SocialHandler) Unfollow(c*gin.Context){
	//绑定到结构体
	var req UnfollowRequest
	if err:=c.ShouldBindJSON(&req);err!=nil{
		c.JSON(apierror.ClassifyHTTPStatus(err),gin.H{"error":err.Error()})
		return
	}
	if req.VloggerID<=0{
		c.JSON(http.StatusBadRequest,gin.H{"error":"vlogger_id is required"})
		return
	}
	//获取FollowerID
	FollowerID,err:=jwt.GetAccountID(c)
	if err!=nil{
		c.JSON(http.StatusUnauthorized,gin.H{"error":err.Error()})
		return
	}
	social := &Social{
		FollowerID: FollowerID,
		VloggerID:  req.VloggerID,
	}
	if err := h.service.Unfollow(c.Request.Context(), social); err != nil {
		c.JSON(apierror.ClassifyHTTPStatus(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "unfollowed"})
}

//粉丝列表
func (h *SocialHandler) GetAllFollowers(c *gin.Context) {
	var req GetAllFollowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(apierror.ClassifyHTTPStatus(err), gin.H{"error": err.Error()})
		return
	}
	vloggerID := req.VloggerID
	if vloggerID == 0 { //查当前用户的粉丝列表
		accountID, err := jwt.GetAccountID(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		vloggerID = accountID
	}

	followers, err := h.service.GetAllFollowers(c.Request.Context(), vloggerID)
	if err != nil {
		c.JSON(apierror.ClassifyHTTPStatus(err), gin.H{"error": err.Error()})
		return
	}
	if followers == nil {
		followers = []*account.Account{}
	}
	followerCount, _ := h.service.CountFollowers(c.Request.Context(), vloggerID)
	c.JSON(http.StatusOK, GetAllFollowResponse{Followers: followers, FollowerCount: followerCount})
}

//关注列表
func (h *SocialHandler) GetAllVloggers(c *gin.Context) {
	var req GetAllVloggerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(apierror.ClassifyHTTPStatus(err), gin.H{"error": err.Error()})
		return
	}

	followerID := req.FollowerID
	if followerID == 0 {
		accountID, err := jwt.GetAccountID(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		followerID = accountID
	}

	vloggers, err := h.service.GetAllVloggers(c.Request.Context(), followerID)
	if err != nil {
		c.JSON(apierror.ClassifyHTTPStatus(err), gin.H{"error": err.Error()})
		return
	}
	if vloggers == nil {
		vloggers = []*account.Account{}
	}
	vloggerCount, _ := h.service.CountVloggers(c.Request.Context(), followerID)
	c.JSON(http.StatusOK, GetAllVloggerResponse{Vloggers: vloggers, VloggerCount: vloggerCount})
}

func (h *SocialHandler) GetCounts(c *gin.Context) {
	accountID, err := jwt.GetAccountID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	followerCount, _ := h.service.CountFollowers(c.Request.Context(), accountID)
	vloggerCount, _ := h.service.CountVloggers(c.Request.Context(), accountID)
	c.JSON(http.StatusOK, SocialCounts{FollowerCount: followerCount, VloggerCount: vloggerCount})
}