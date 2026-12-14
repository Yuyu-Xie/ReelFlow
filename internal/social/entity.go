package social 
import "github.com/Yuyu-Xie/ReelFlow/internal/account"

type Social struct{
	ID uint `gorm:"primaryKey"` //一条关注记录的ID
	FollowerID uint `gorm:"not null;index:idx_social_follower;uniqueIndex:idx_social_follower_vlogger"` //粉丝ID
	VloggerID uint `gorm:"not null;index:idx_social_vlogger;uniqueIndex:idx_social_follower_vlogger"` //被关注者ID
}

//关注
type FollowRequest struct{
	VloggerID uint `json:"vlogger_id"`
}

//取关
type UnfollowRequest struct{
	VloggerID uint `json:"vlogger_id"`
}

//所有粉丝
type GetAllFollowRequest struct{
	VloggerID uint `json:"vlogger_id"`
}


type GetAllFollowResponse struct{
	Followers []*account.Account `json:"followers"`
	FollowerCount int64 `json:"follower_count"`
}

//所有关注者
type GetAllVloggerRequest struct{
	FollowerID uint `json:"follower_id"`
}

type GetAllVloggerResponse struct{
	Vloggers []*account.Account `json:"vloggers"`
	VloggerCount int64 `json:"vlogger_count"`
}

//粉丝和关注数
type SocialCounts struct{
	FollowerCount int64 `json:"follower_count"`
	VloggerCount int64 `json:"vlogger_count"`
}

