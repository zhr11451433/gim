package friend

import (
	"context"
	"errors"
	"gim/user_account"
	"strings"
	"time"
	"unicode/utf8"
)

// UserReader 此接口由user_account.UserAccountService实现
type UserReader interface {
	GetProfile(ctx context.Context, userID uint64) (*user_account.ProfileResp, error)
	GetUsersByIDs(ctx context.Context, ids []uint64) (map[uint64]*user_account.ProfileResp, error)
	ExistsByID(ctx context.Context, userID uint64) (bool, error)
	SearchUsers(ctx context.Context, currentUserID uint64, keyword string, limit int) ([]*user_account.ProfileResp, error)
}

var _ UserReader = (*user_account.UserAccountService)(nil)

var (
	ErrCannotAddSelf      = errors.New("cannot add yourself as a friend")
	ErrInvalidMessage     = errors.New("invalid friend request message")
	ErrAlreadyFriends     = errors.New("already friends")
	ErrRequestAlreadySent = errors.New("friend request already sent")
	ErrInvalidRequestID   = errors.New("invalid request id")
	ErrInvalidRemark      = errors.New("invalid friend remark")
	ErrNoPermission       = errors.New("no permission to handle this request")
)

type FriendsService struct {
	repo       FriendRepository
	userReader UserReader
}

func NewFriendsService(repo FriendRepository, userRepo UserReader) *FriendsService {
	return &FriendsService{repo: repo, userReader: userRepo}
}

// SendFriendRequest 前端请求参数（不接收 FromUserID，统一由后端从 JWT 中间件取当前用户）
type SendFriendRequest struct {
	ToUserID uint64 `json:"to_user_id"`
	Message  string `json:"message"`
}

// SendFriendResp 返回结果，告诉前端是普通发出了申请，还是因为对方先申请过而直接成了好友
type SendFriendResp struct {
	AutoAccepted bool `json:"auto_accepted"`
}

// SendFriend 发送好友申请
func (s *FriendsService) SendFriend(ctx context.Context, currentUserID uint64, request SendFriendRequest) (*SendFriendResp, error) {
	// 1. 基础参数校验
	if request.ToUserID == 0 {
		return nil, ErrUserNotFound
	}
	if currentUserID == request.ToUserID {
		return nil, ErrCannotAddSelf
	}
	msg := strings.TrimSpace(request.Message)
	if utf8.RuneCountInString(msg) > 128 {
		return nil, ErrInvalidMessage
	}

	// 2. 校验目标用户是否存在
	exists, err := s.userReader.ExistsByID(ctx, request.ToUserID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrUserNotFound
	}

	// 3. 校验双方是否已经是好友
	isFriend, err := s.repo.IsFriend(ctx, currentUserID, request.ToUserID)
	if err != nil {
		return nil, err
	}
	if isFriend {
		return nil, ErrAlreadyFriends
	}

	// 4. 校验自己是否已经发过待处理的申请（防重复发送）
	_, err = s.repo.FindPendingRequest(ctx, currentUserID, request.ToUserID)
	if err == nil {
		return nil, ErrRequestAlreadySent
	}
	if !errors.Is(err, ErrRequestNotFound) {
		return nil, err
	}

	// 5. 校验对方是否已经向我发过待处理的申请（双向奔赴：直接同意成为好友）
	reverseReq, err := s.repo.FindPendingRequest(ctx, request.ToUserID, currentUserID)
	if err == nil {
		if err := s.repo.AcceptFriendRequest(ctx, reverseReq.ID, reverseReq.FromUserID, reverseReq.ToUserID); err != nil {
			return nil, err
		}
		return &SendFriendResp{AutoAccepted: true}, nil
	}
	if !errors.Is(err, ErrRequestNotFound) {
		return nil, err
	}

	// 6. 写入新的待处理好友申请
	req := &FriendRequest{
		FromUserID: currentUserID,
		ToUserID:   request.ToUserID,
		Message:    msg,
		Status:     RequestStatusPending,
	}
	if err := s.repo.SendFriendRequest(ctx, req); err != nil {
		return nil, err
	}
	return &SendFriendResp{AutoAccepted: false}, nil
}

// ReceivedRequestItem 收到的单条好友申请（申请表字段 + 申请人公开资料拼装而成）
type ReceivedRequestItem struct {
	RequestID  uint64    `json:"request_id"`   // 申请记录 ID（前端点同意/拒绝时回传这个 ID）
	FromUserID uint64    `json:"from_user_id"` // 申请人用户 ID
	UserName   string    `json:"user_name"`    // 申请人昵称
	Avatar     string    `json:"avatar"`       // 申请人头像
	Signature  string    `json:"signature"`    // 申请人个性签名
	Sex        uint8     `json:"sex"`          // 申请人性别
	Message    string    `json:"message"`      // 验证附言
	Status     uint8     `json:"status"`       // 0=待处理 1=已同意 2=已拒绝
	CreatedAt  time.Time `json:"created_at"`   // 申请发起时间
	UpdatedAt  time.Time `json:"updated_at"`   // 最近状态更新时间
}

// ReceivedRequestsResp 收到的好友申请列表响应
type ReceivedRequestsResp struct {
	List         []*ReceivedRequestItem `json:"list"`          // 申请列表（待处理排在最前）
	PendingCount int                    `json:"pending_count"` // 待处理申请总数（给前端显示红点角标用）
}

// FriendItem 好友列表条目 & 好友详情共用结构（好友关系字段 + 用户公开资料拼装而成）
type FriendItem struct {
	UserID      uint64    `json:"user_id"`      // 好友的用户 ID
	UserName    string    `json:"user_name"`    // 好友原昵称
	PhoneNumber string    `json:"phone_number"` // 好友手机号（好友详情展示用）
	Avatar      string    `json:"avatar"`       // 好友头像
	Signature   string    `json:"signature"`    // 好友个性签名
	Sex         uint8     `json:"sex"`          // 好友性别
	Remark      string    `json:"remark"`       // 我给好友设置的备注名（为空时前端优先展示 UserName）
	CreatedAt   time.Time `json:"created_at"`   // 成为好友的时间
}

// UpdateRemarkReq 修改好友备注名请求参数
type UpdateRemarkReq struct {
	FriendID uint64 `json:"friend_id"` // 要修改备注的好友 ID
	Remark   string `json:"remark"`    // 新备注名（传空字符串表示清空备注）
}

// SearchUsers 搜索用户（GET /friend/search?keyword=冰糖&limit=20）
func (s *FriendsService) SearchUsers(ctx context.Context, currentUserID uint64, keyword string, limit int) ([]*user_account.ProfileResp, error) {
	return s.userReader.SearchUsers(ctx, currentUserID, keyword, limit)
}

// ListReceivedRequests 查看我收到的好友申请列表
func (s *FriendsService) ListReceivedRequests(ctx context.Context, currentUserID uint64) (*ReceivedRequestsResp, error) {
	// 第一步：从好友申请表查出所有发给我的记录（to_user_id = currentUserID）
	// Repo 层已经按 status ASC, updated_at DESC, id DESC 排序，所以待处理的会排在最前面
	reqs, err := s.repo.ListReceivedRequests(ctx, currentUserID)
	if err != nil {
		return nil, err
	}

	// 如果一条申请都没有，显式返回空切片 []*ReceivedRequestItem{} 而不是 nil
	// 原因：Go 的 nil 切片序列化成 JSON 会变成 null，空切片序列化是 []，前端直接遍历不会报错
	if len(reqs) == 0 {
		return &ReceivedRequestsResp{
			List:         []*ReceivedRequestItem{},
			PendingCount: 0,
		}, nil
	}

	// 第二步：收集所有申请人的 userID，一次性批量查询用户资料
	// 为什么不放进 for 循环里逐个调 GetProfile？因为循环查库会导致 N+1 查询，申请一多性能很差
	fromIDs := make([]uint64, 0, len(reqs))
	for _, r := range reqs {
		fromIDs = append(fromIDs, r.FromUserID)
	}
	// GetUsersByIDs 内部已经做了 ID 去重，返回 map[userID]*ProfileResp，后续可 O(1) 取值
	userMap, err := s.userReader.GetUsersByIDs(ctx, fromIDs)
	if err != nil {
		return nil, err
	}

	// 第三步：按原始排序遍历申请记录，把“申请信息 + 申请人资料”拼装成前端需要的 DTO
	list := make([]*ReceivedRequestItem, 0, len(reqs))
	pendingCount := 0
	for _, r := range reqs {
		user, ok := userMap[r.FromUserID]
		if !ok {
			// 容错处理：极端情况下如果该申请人账号已被物理删除，直接跳过，避免后面 user.UserName 空指针 panic
			continue
		}
		if r.Status == RequestStatusPending {
			pendingCount++
		}
		list = append(list, &ReceivedRequestItem{
			RequestID:  r.ID,
			FromUserID: r.FromUserID,
			UserName:   user.UserName,
			Avatar:     user.Avatar,
			Signature:  user.Signature,
			Sex:        user.Sex,
			Message:    r.Message,
			Status:     r.Status,
			CreatedAt:  r.CreatedAt,
			UpdatedAt:  r.UpdatedAt,
		})
	}

	return &ReceivedRequestsResp{
		List:         list,
		PendingCount: pendingCount,
	}, nil
}

// AcceptFriendRequest 同意好友申请
func (s *FriendsService) AcceptFriendRequest(ctx context.Context, currentUserID, requestID uint64) error {
	// 第一步：校验请求 ID 合法性
	if requestID == 0 {
		return ErrInvalidRequestID
	}

	// 第二步：先根据 requestID 查数据库里的真实记录
	// 原则：永远不要信任前端传来的 from_user_id，所有关键参与方必须以数据库记录为准
	req, err := s.repo.FindRequestByID(ctx, requestID)
	if err != nil {
		return err
	}

	// 第三步：越权校验——只能由这条申请的接收方（ToUserID）来同意
	// 防止恶意用户随便猜一个别人的 requestID 替别人点同意
	if req.ToUserID != currentUserID {
		return ErrNoPermission
	}

	// 第四步：状态校验——只有“待处理”的申请才能被同意
	// 防止重复点击同意，或者把已经“拒绝”的历史申请强行改成同意
	if req.Status != RequestStatusPending {
		return ErrRequestAlreadyHandled
	}

	// 第五步：执行 Repo 层的事务操作
	// 在同一个事务里：把申请状态改为已同意 + 写入 (From->To) 和 (To->From) 两条好友关系
	// 即使高并发下两个请求同时穿透了第四步，Repo 层的 WHERE status = pending + RowsAffected == 0 也会兜底拦截
	return s.repo.AcceptFriendRequest(ctx, req.ID, req.FromUserID, req.ToUserID)
}

// RejectFriendRequest 拒绝好友申请
func (s *FriendsService) RejectFriendRequest(ctx context.Context, currentUserID, requestID uint64) error {
	// 第一步：校验请求 ID 合法性
	if requestID == 0 {
		return ErrInvalidRequestID
	}

	// 第二步：查数据库里的真实申请记录
	req, err := s.repo.FindRequestByID(ctx, requestID)
	if err != nil {
		return err
	}

	// 第三步：越权校验——只有申请接收方能拒绝
	if req.ToUserID != currentUserID {
		return ErrNoPermission
	}

	// 第四步：状态校验——只能拒绝“待处理”的申请
	if req.Status != RequestStatusPending {
		return ErrRequestAlreadyHandled
	}

	// 第五步：将申请状态更新为已拒绝（Repo 层 SQL 同样带 status = pending 防并发）
	return s.repo.RejectFriendRequest(ctx, req.ID, currentUserID)
}

// ListFriends 查看我的好友列表
func (s *FriendsService) ListFriends(ctx context.Context, currentUserID uint64) ([]*FriendItem, error) {
	// 第一步：查出当前用户的全部单边好友关系（user_id = currentUserID）
	// 因为建好友时是双向存两条，查自己的好友列表只需按 user_id 查单边，索引命中率极高
	relations, err := s.repo.ListFriends(ctx, currentUserID)
	if err != nil {
		return nil, err
	}

	// 没好友时返回空切片，避免前端收到 null
	if len(relations) == 0 {
		return []*FriendItem{}, nil
	}

	// 第二步：提取所有好友 ID，一次性批量查出好友的最新公开资料（避免 N+1 查询）
	friendIDs := make([]uint64, 0, len(relations))
	for _, rel := range relations {
		friendIDs = append(friendIDs, rel.FriendID)
	}
	userMap, err := s.userReader.GetUsersByIDs(ctx, friendIDs)
	if err != nil {
		return nil, err
	}

	// 第三步：按关系表查询顺序拼装“用户资料 + 我的备注名 + 成为好友时间”
	list := make([]*FriendItem, 0, len(relations))
	for _, rel := range relations {
		user, ok := userMap[rel.FriendID]
		if !ok {
			// 容错：好友账号不存在时跳过，防止空指针
			continue
		}
		list = append(list, &FriendItem{
			UserID:      user.ID,
			UserName:    user.UserName,
			PhoneNumber: user.PhoneNumber,
			Avatar:      user.Avatar,
			Signature:   user.Signature,
			Sex:         user.Sex,
			Remark:      rel.Remark,
			CreatedAt:   rel.CreatedAt,
		})
	}
	return list, nil
}

// UpdateRemark 修改我对某个好友的备注名
func (s *FriendsService) UpdateRemark(ctx context.Context, currentUserID uint64, req UpdateRemarkReq) error {
	// 第一步：基础校验
	if req.FriendID == 0 || req.FriendID == currentUserID {
		return ErrNotFriends
	}

	// 第二步：清洗并校验备注名长度
	// 用 utf8.RuneCountInString 按“字符数”而不是字节数判断，确保中文也能存满 32 个字（对应 varchar(32)）
	// 注意：允许 remark == ""，表示清空备注名，恢复显示好友原昵称
	remark := strings.TrimSpace(req.Remark)
	if utf8.RuneCountInString(remark) > 32 {
		return ErrInvalidRemark
	}

	// 第三步：先确认双方是好友关系
	// 为什么不靠 SQL Update 的 RowsAffected == 0 来判断是否不是好友？
	// 因为 MySQL 里“新备注和旧备注完全相同”时 RowsAffected 也是 0，会误判成 ErrNotFriends！
	// 先查一次 IsFriend 就能精准区分“不是好友”和“备注内容没变化”。
	isFriend, err := s.repo.IsFriend(ctx, currentUserID, req.FriendID)
	if err != nil {
		return err
	}
	if !isFriend {
		return ErrNotFriends
	}

	// 第四步：单边更新备注名（只改 user_id = currentUserID 这条记录）
	return s.repo.UpdateRemark(ctx, currentUserID, req.FriendID, remark)
}

// DeleteFriend 删除好友（双向解除）
func (s *FriendsService) DeleteFriend(ctx context.Context, currentUserID, friendID uint64) error {
	// 第一步：基础校验——不能删 0，也不能删自己
	if friendID == 0 || friendID == currentUserID {
		return ErrNotFriends
	}

	// 第二步：先校验当前确实是好友
	// 虽然 Repo 层 DeleteFriend 里也有 RowsAffected == 0 返回 ErrNotFriends，
	// 但提前做一次轻量的 IsFriend 检查，可以避免非好友请求白白开启一次数据库事务。
	isFriend, err := s.repo.IsFriend(ctx, currentUserID, friendID)
	if err != nil {
		return err
	}
	if !isFriend {
		return ErrNotFriends
	}

	// 第三步：在事务里双向删除 (currentUserID -> friendID) 和 (friendID -> currentUserID) 两条好友记录
	if err := s.repo.DeleteFriend(ctx, currentUserID, friendID); err != nil {
		return err
	}

	// TODO: 后续接入会话/消息模块后，在这里同步删除双方的私聊会话记录，
	// 满足 doc.md 中“删除好友不保留历史会话、不显示在会话列表”的约定。
	return nil
}
