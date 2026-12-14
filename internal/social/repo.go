package social
import(
	"context"
	"github.com/Yuyu-Xie/ReelFlow/internal/account"

	"gorm.io/gorm"
)

type SocialRepository struct{
	db *gorm.DB
}

func NewSocialRepository(db*gorm.DB)*SocialRepository{
	return &SocialRepository{db:db}
}

//关注
func (r*SocialRepository)Follow(ctx context.Context,social *Social) error{
	return r.db.WithContext(ctx).Create(social).Error
}

//取关-删除关注记录
func(r *SocialRepository) Unfollow(ctx context.Context,social *Social)error{
	return r.db.WithContext(ctx).Where("follower_id=? AND vlogger_id=?",social.FollowerID,social.VloggerID).Delete(&Social{}).Error
}

//所有粉丝
func (r *SocialRepository)GetAllFollowers(ctx context.Context,VloggerID uint)([]*account.Account,error){
	var relations []Social //接受查询到的关注关系行
	if err:=r.db.WithContext(ctx).
		Model(&Social{}).
		Where("vlogger_id=?",VloggerID).
		Limit(200). //最多取200条关注记录
		Find(&relations).Error;err!=nil{
			return nil,err
	}

	followerIDs:=make([]uint,0,len(relations)) //粉丝ID
	for _,rel:=range relations{
		followerIDs=append(followerIDs,rel.FollowerID)
	}
	if len(followerIDs)==0{
		return []*account.Account{},nil
	}

	var followers []*account.Account //粉丝Account
	if err:=r.db.WithContext(ctx).
		Model(&account.Account{}).
		Where("id IN ?",followerIDs).
		Find(&followers).Error;err!=nil{
			return nil,err
	}
	return followers,nil
}

//所有关注者
func (r*SocialRepository)GetAllVloggers(ctx context.Context,FollowerID uint)([]*account.Account,error){
	var relations []Social
	if err:=r.db.WithContext(ctx).
		Model(&Social{}).
		Where("follower_id= ?",FollowerID).
		Limit(200).
		Find(&relations).Error;err!=nil{
			return nil,err
		}

	vloggerIDs:=make([]uint,0,len(relations))
	for _,rel:=range relations{
		vloggerIDs=append(vloggerIDs,rel.VloggerID)
	}
	if len(vloggerIDs)==0{
		return []*account.Account{},nil
	}

	var vloggers []*account.Account
	if err:=r.db.WithContext(ctx).
		Model(&account.Account{}).
		Where("id IN ?",vloggerIDs).
		Find(&vloggers).Error;err!=nil{
			return nil,err
		}
	return vloggers,nil
}

//判断是否关注
func (r*SocialRepository) IsFollowed(ctx context.Context,social *Social)(bool,error){
	var count int64
	if err:=r.db.WithContext(ctx).
		Model(&Social{}).
		Where("follower_id=? AND vlogger_id=?",social.FollowerID,social.VloggerID).
		Count(&count).Error;err!=nil{
			return false,err
		}
	return count>0,nil
}

//粉丝数
func (r*SocialRepository)CountFollowers(ctx context.Context,vloggerID uint)(int64,error){
	var count int64
	if err:=r.db.WithContext(ctx).Model(&Social{}).Where("vlogger_id=?",vloggerID).Count(&count).Error;err!=nil{
		return 0,err
	}
	return count,nil
}

//关注数
func (r*SocialRepository)CountVloggers(ctx context.Context,followerID uint)(int64,error){
	var count int64
	if err := r.db.WithContext(ctx).Model(&Social{}).Where("follower_id = ?", followerID).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}