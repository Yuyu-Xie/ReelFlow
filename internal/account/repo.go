package account

import (
	"context"
	"gorm.io/gorm"
)

type AccountRepository struct {
	db *gorm.DB //数据库连接的句柄
}

func NewAccountRepository(db *gorm.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

// 把新用户写进数据库
func (ar *AccountRepository) CreateAccount(ctx context.Context, account *Account) error {
	if err := ar.db.WithContext(ctx).Create(account).Error; err != nil {
		return err
	}
	return nil
}

// 改名
func (ar *AccountRepository) Rename(ctx context.Context, id uint, newName string) error {
	result := ar.db.WithContext(ctx).Model(&Account{}).Where("id=?", id).Update("username", newName)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (ar *AccountRepository) RenameWithToken(ctx context.Context, id uint, newName string, token string) error {
	return ar.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&Account{}).Where("id=?", id).Update("username", newName)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Model(&Account{}).Where("id=?", id).Update("token", token).Error; err != nil {
			return err
		}
		return nil
	})
}

// 改密码
func (ar *AccountRepository) ChangePassword(ctx context.Context, id uint, newPassword string) error {
	if err := ar.db.WithContext(ctx).Model(&Account{}).Where("id=?", id).Update("password", newPassword).Error; err != nil {
		return err
	}
	return nil
}

// 根据ID查找
func (ar *AccountRepository) FindByID(ctx context.Context, id uint) (*Account, error) {
	var account Account
	if err := ar.db.WithContext(ctx).First(&account, id).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

// 根据用户名查找
func (ar *AccountRepository) FindByUsername(ctx context.Context, username string) (*Account, error) {
	var account Account
	if err := ar.db.WithContext(ctx).Where("username=?", username).First(&account).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

//登录
//登出
//更新头像
//更新令牌
