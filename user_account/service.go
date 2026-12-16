package user_account

import (
	"context"
	"errors"
	"gim/auth"
	"strings"
	"unicode/utf8"
)

var (
	ErrPhoneNumber = errors.New("invalid phone number")
	ErrPassword    = errors.New("invalid password")
	ErrUserName    = errors.New("invalid name")
	// ErrCode 错误的验证码
	ErrCode = errors.New("invalid verification")
)

//业务层依赖抽象而不是具体的某个结构体

type UserAccountService struct {
	repo UserAccountRepository
	JWT  *auth.JWTManager
}

func NewUserAccountService(repo UserAccountRepository, jwt *auth.JWTManager) *UserAccountService {
	return &UserAccountService{repo: repo, JWT: jwt}
}

type RegisterReq struct {
	UserName    string `json:"user_name"`
	Password    string `json:"password"`
	PhoneNumber string `json:"phone_number"`
	//验证码
	Code string `json:"code"`
}

const verifyNumber = "000000"

// 校验验证码是否正确 这里默认000000正确
func verify(number string) bool {
	return strings.EqualFold(number, verifyNumber)
}

// Register 用户注册 名称 电话号码 密码
func (s *UserAccountService) Register(ctx context.Context, req *RegisterReq) error {
	//对用户名称格式 手机号格式 密码格式验证是否正确 并且判断是否取了已经存在的名称
	if len(req.PhoneNumber) != 11 {
		return ErrPhoneNumber
	}
	if len(req.Password) == 0 || len(req.Password) > 8 {
		return ErrPassword
	}
	if !verify(req.Code) {
		return ErrCode
	}
	nameLen := utf8.RuneCountInString(req.UserName)
	if nameLen == 0 || nameLen > 32 {
		return ErrUserName
	}
	_, err := s.repo.FindByName(ctx, req.UserName)
	//名称重复修改就行
	if err == nil {
		return ErrUserName
	}
	if !errors.Is(err, ErrUserNotFound) {
		return err
	}
	//首先判断用户是否已经存在 ==nil代表找到用户
	_, err = s.repo.FindByPhone(ctx, req.PhoneNumber)
	if err == nil {
		return ErrUserAlreadyExist
	}
	if !errors.Is(err, ErrUserNotFound) {
		return err
	}

	//需要对用户的密码加密
	hashedPwd, err := hashPassword(req.Password)
	if err != nil {
		return err
	}
	//需要对用户的密码加密
	userAccount := &UserAccount{
		PhoneNumber: req.PhoneNumber,
		//密码加密之后完成
		Password: hashedPwd,
		UserName: req.UserName,
	}
	return s.repo.CreateAccount(ctx, userAccount)
}

type LoginReq struct {
	PhoneNumber string `json:"phone_number"`
	Password    string `json:"password"`
}
type LoginResp struct {
	ID       uint64 `json:"id"`
	UserName string `json:"user_name"`
	Token    string `json:"token"`
}

// Login 用户登陆 登陆只要电话号码+密码
func (s *UserAccountService) Login(ctx context.Context, req *LoginReq) (*LoginResp, error) {
	if len(req.PhoneNumber) != 11 {
		return nil, ErrPhoneNumber
	}
	if len(req.Password) == 0 || len(req.Password) > 8 {
		return nil, ErrPassword
	}
	//登陆只需匹配数据库中是否有这个用户即可
	userAccount, err := s.repo.FindByPhone(ctx, req.PhoneNumber)
	if err != nil {
		//没找到表示需要去注册
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	//err==nil 找到用户
	//密码匹配 通过hash匹配
	if !checkPassword(userAccount.Password, req.Password) {
		return nil, ErrPassword
	}
	token, err := s.JWT.GenerateToken(userAccount.ID)
	if err != nil {
		return nil, err
	}
	return &LoginResp{
		UserName: userAccount.UserName,
		ID:       userAccount.ID,
		Token:    token,
	}, nil
}

// UpdatePasswordReq 用户忘记密码
type UpdatePasswordReq struct {
	PhoneNumber string `json:"phone_number"`
	Password    string `json:"password"`
	Code        string `json:"code"`
}

func (s *UserAccountService) UpdatePassword(ctx context.Context, req *UpdatePasswordReq) error {
	if len(req.PhoneNumber) != 11 {
		return ErrPhoneNumber
	}
	if len(req.Password) == 0 || len(req.Password) > 8 {
		return ErrPassword
	}

	if !verify(req.Code) {
		return ErrCode
	}
	newPassword, err := hashPassword(req.Password)
	if err != nil {
		return err
	}
	return s.repo.UpdatePassword(ctx, req.PhoneNumber, newPassword)
}

// Logout 退出登录：将当前 token 加入黑名单
func (s *UserAccountService) Logout(ctx context.Context, token string) error {
	return s.JWT.RevokeToken(ctx, token)
}
