package account

import (
	"context"
	"errors"

	rediscache "github.com/Yuyu-Xie/ReelFlow/internal/middleware/redis"

	"golang.org/x/crypto/bcrypt"
)

type AccountService struct {
	accountRepository *AccountRepository
	cache             *rediscache.Client
}

var (
	ErrUsernameTaken       = errors.New("username already exists")
	ErrNewUsernameRequired = errors.New("new_username is required")
)

func NewAccountService(AccountRepository *AccountRepository, cache *rediscache.Client) *AccountService {
	return &AccountService{accountRepository: AccountRepository, cache: cache}
}

// CreateAccount:用户名查重+bcrypt哈希
func (as *AccountService) CreateAccount(ctx context.Context, account *Account) error {
	//把用户输入的明文密码用bcrypt算法哈希成密文
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(account.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	account.Password = string(passwordHash)
	//不同方法
	if err := as.accountRepository.CreateAccount(ctx, account); err != nil {
		return err
	}
	return nil
}

//Rename

//Login:查用户+比对密码+签JWT
