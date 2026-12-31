package user_account

import (
	"context"
	"errors"
	"gim/auth"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	ErrPhoneNumber = errors.New("invalid phone number")
	ErrPassword    = errors.New("invalid password")
	ErrUserName    = errors.New("invalid name")
	// ErrCode 错误的验证码
	ErrCode      = errors.New("invalid verification")
	ErrAvatar    = errors.New("invalid avatar")
	ErrSex       = errors.New("invalid sex")
	ErrSignature = errors.New("invalid signature")
)

//业务层依赖抽象而不是具体的某个结构体

type UserAccountService struct {
	repo   UserAccountRepository
	JWT    *auth.JWTManager
	filter NameFilter
}

func NewUserAccountService(repo UserAccountRepository, jwt *auth.JWTManager, filter NameFilter) *UserAccountService {
	return &UserAccountService{repo: repo, JWT: jwt, filter: filter}
}

type RegisterReq struct {
	Password    string `json:"password"`
	PhoneNumber string `json:"phone_number"`
	//验证码
	Code string `json:"code"`
}

const DefaultName = "gim_"

type RegisterResp struct {
	ID       uint64 `json:"id"`
	UserName string `json:"user_name"`
	Token    string `json:"token"`
}

const verifyNumber = "000000"

// 校验验证码是否正确 这里默认000000正确
func verify(number string) bool {
	return strings.EqualFold(number, verifyNumber)
}

// Register 用户注册 电话号码 密码
func (s *UserAccountService) Register(ctx context.Context, req *RegisterReq) (*RegisterResp, error) {
	//对用户名称格式 手机号格式 密码格式验证是否正确 并且判断是否取了已经存在的名称
	if len(req.PhoneNumber) != 11 {
		return nil, ErrPhoneNumber
	}
	if len(req.Password) == 0 || len(req.Password) > 8 {
		return nil, ErrPassword
	}
	if !verify(req.Code) {
		return nil, ErrCode
	}
	defaultName := DefaultName + req.PhoneNumber
	//首先判断用户是否已经存在 ==nil代表找到用户
	_, err := s.repo.FindByPhone(ctx, req.PhoneNumber)
	if err == nil {
		return nil, ErrUserAlreadyExist
	}
	if !errors.Is(err, ErrUserNotFound) {
		return nil, err
	}

	//需要对用户的密码加密
	hashedPwd, err := hashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	//需要对用户的密码加密
	userAccount := &UserAccount{
		PhoneNumber: req.PhoneNumber,
		//密码加密之后完成
		Password: hashedPwd,
		UserName: defaultName,
	}
	// CreateAccount 成功后，GORM 会自动把 MySQL 生成的自增主键回填到 userAccount.ID
	if err := s.repo.CreateAccount(ctx, userAccount); err != nil {
		return nil, err
	}

	if s.filter != nil {
		_ = s.filter.Add(ctx, defaultName)
	}

	// 注册即登录：签发 JWT Token
	token, err := s.JWT.GenerateToken(userAccount.ID)
	if err != nil {
		return nil, err
	}

	return &RegisterResp{
		ID:       userAccount.ID,
		UserName: userAccount.UserName,
		Token:    token,
	}, nil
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

type UpdateProfileReq struct {
	//用 *string 指针区分“前端没传这个字段（nil，不改）”和“前端传了空串（""，清空）
	UserName  *string `json:"user_name"`
	Signature *string `json:"signature"`
	Avatar    *string `json:"avatar"`
	Sex       *uint8  `json:"sex"`
}

// UpdateUserProfile 用户更改个人信息
func (s *UserAccountService) UpdateUserProfile(ctx context.Context, userID uint64, req *UpdateProfileReq) (*ProfileResp, error) {
	// 1. 先确认用户存在
	if _, err := s.repo.FindByID(ctx, userID); err != nil {
		return nil, err
	}
	// 2. 按需往 updates map 里塞要修改的字段
	updates := make(map[string]any)
	if req.UserName != nil {
		name := strings.TrimSpace(*req.UserName)
		nameLen := utf8.RuneCountInString(name)
		if nameLen == 0 || nameLen > 32 {
			return nil, ErrUserName
		}
		// 查重：如果名字被别人占用了就报错（注意排除掉自己）
		exist, err := s.repo.FindByName(ctx, name)
		if err == nil && exist.ID != userID {
			return nil, ErrUserName
		}
		if err != nil && !errors.Is(err, ErrUserNotFound) {
			return nil, err
		}
		updates["user_name"] = name
	}
	if req.Avatar != nil {
		if len(*req.Avatar) > 255 {
			return nil, ErrAvatar
		}
		updates["avatar"] = *req.Avatar
	}
	if req.Signature != nil {
		if utf8.RuneCountInString(*req.Signature) > 128 {
			return nil, ErrSignature
		}
		updates["signature"] = *req.Signature
	}
	if req.Sex != nil {
		if *req.Sex > 2 { // 只允许 0(保密) / 1(男) / 2(女)
			return nil, ErrSex
		}
		updates["sex"] = *req.Sex
	}
	// 3. 交给仓储层更新
	if err := s.repo.UpdateProfile(ctx, userID, updates); err != nil {
		return nil, err
	}
	if newName, ok := updates["user_name"].(string); ok && s.filter != nil {
		_ = s.filter.Add(ctx, newName)
	}
	return s.GetProfile(ctx, userID)
}

type ProfileResp struct {
	ID          uint64 `json:"id"`
	UserName    string `json:"user_name"`
	PhoneNumber string `json:"phone_number"`
	Avatar      string `json:"avatar"`
	Signature   string `json:"signature"`
	Sex         uint8  `json:"sex"`
}

// GetProfile 获取个人资料
func (s *UserAccountService) GetProfile(ctx context.Context, userID uint64) (*ProfileResp, error) {
	u, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &ProfileResp{
		ID:          u.ID,
		UserName:    u.UserName,
		PhoneNumber: u.PhoneNumber,
		Avatar:      u.Avatar,
		Signature:   u.Signature,
		Sex:         u.Sex,
	}, nil
}

// WarmUpNameFilter 服务启动时把数据库已有昵称批量预热进布隆过滤器
func (s *UserAccountService) WarmUpNameFilter(ctx context.Context) error {
	if s.filter == nil {
		return nil
	}
	names, err := s.repo.ListAllUserNames(ctx)
	if err != nil {
		return err
	}
	return s.filter.AddBatch(ctx, names)
}

// CheckUserName 实时检测昵称是否可用（true=可用，false=已被占用）
func (s *UserAccountService) CheckUserName(ctx context.Context, name string) (bool, error) {
	name = strings.TrimSpace(name)
	nameLen := utf8.RuneCountInString(name)
	if nameLen == 0 || nameLen > 32 {
		return false, ErrUserName
	}

	// 第一关：布隆过滤器（说不存在就 100% 可用，直接返回，零 DB 查询）
	if s.filter != nil {
		mightExist, err := s.filter.MightContain(ctx, name)
		// 注意容错：如果 Redis 临时抖动报错，不要直接挂掉，而是往下走降级查 MySQL
		if err == nil && !mightExist {
			return true, nil
		}
	}

	// 第二关：布隆说“可能存在”时回查 MySQL 二次确认（消除误判 + 兼容改名释放旧昵称）
	_, err := s.repo.FindByName(ctx, name)
	if errors.Is(err, ErrUserNotFound) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return false, nil
}

var phoneRegex = regexp.MustCompile(`^1[3-9]\d{9}$`)

func isPhoneNumber(input string) bool {
	return phoneRegex.MatchString(input)
}

// toProfileResp 将数据库实体转换为对外公开的资料结构（隔离密码等敏感字段）
func toProfileResp(u *UserAccount) *ProfileResp {
	return &ProfileResp{
		ID:          u.ID,
		UserName:    u.UserName,
		PhoneNumber: u.PhoneNumber,
		Avatar:      u.Avatar,
		Signature:   u.Signature,
		Sex:         u.Sex,
	}
}

// SearchUsers 通过手机号（优先精准）或昵称（兜底模糊）查找用户
func (s *UserAccountService) SearchUsers(ctx context.Context, currentUserID uint64, keyword string, limit int) ([]*ProfileResp, error) {
	// 1. 去除首尾空白；空关键词直接返回空切片，避免触发 LIKE '%%' 全表扫描
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return []*ProfileResp{}, nil
	}
	// 2. 如果是合法的 11 位手机号，优先走唯一索引精准查询
	if isPhoneNumber(keyword) {
		a, err := s.repo.FindByPhone(ctx, keyword)
		if err == nil {
			// 精准命中：如果是当前用户自己，返回空结果；否则直接返回该用户
			if a.ID == currentUserID {
				return []*ProfileResp{}, nil
			}
			return []*ProfileResp{toProfileResp(a)}, nil
		}
		// 仅当“未找到”时才继续往下兜底查昵称；数据库异常则直接返回错误
		if !errors.Is(err, ErrUserNotFound) {
			return nil, err
		}
	}
	// 3. 非手机号，或手机号未查到 -> 兜底按昵称模糊搜索并按相关度排序
	accounts, err := s.repo.SearchUserByName(ctx, keyword, currentUserID, limit)
	if err != nil {
		return nil, err
	}
	// 使用实际查到的 len(accounts) 初始化容量，避免 limit 为 0 或负数时出问题
	users := make([]*ProfileResp, 0, len(accounts))
	for _, account := range accounts {
		users = append(users, toProfileResp(account))
	}
	return users, nil
}

// GetUsersByIDs 根据一批 userID 批量获取公开资料，返回 map 方便调用方 O(1) 按 ID 取值
func (s *UserAccountService) GetUsersByIDs(ctx context.Context, ids []uint64) (map[uint64]*ProfileResp, error) {
	if len(ids) == 0 {
		return map[uint64]*ProfileResp{}, nil
	}

	// 对传入的 ids 去重（比如申请记录里同一个人可能有多次历史申请）
	uniqueIDs := make([]uint64, 0, len(ids))
	seen := make(map[uint64]struct{}, len(ids))
	for _, id := range ids {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		uniqueIDs = append(uniqueIDs, id)
	}
	if len(uniqueIDs) == 0 {
		return map[uint64]*ProfileResp{}, nil
	}

	accounts, err := s.repo.FindByIDs(ctx, uniqueIDs)
	if err != nil {
		return nil, err
	}

	result := make(map[uint64]*ProfileResp, len(accounts))
	for _, a := range accounts {
		result[a.ID] = toProfileResp(a)
	}
	return result, nil
}

func (s *UserAccountService) ExistsByID(ctx context.Context, userID uint64) (bool, error) {
	ok, err := s.repo.ExistsByID(ctx, userID)
	return ok, err
}
