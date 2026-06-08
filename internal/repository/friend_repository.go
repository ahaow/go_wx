package repository

import (
	"context"
	"database/sql"
	"go_wx/internal/model"
	"go_wx/internal/pkg/response"

	"github.com/jmoiron/sqlx"
)

// FriendRepository 定义好友相关的数据访问能力。
// repository 层只负责 SQL 和数据库事务，不判断“能不能加好友”这种业务规则。
type FriendRepository interface {
	CreateRequest(ctx context.Context, item *model.FriendRequest) error
	FindPendingRequest(ctx context.Context, fromUserID, toUserID uint64) (*model.FriendRequest, error)
	FindRequestByID(ctx context.Context, id uint64) (*model.FriendRequest, error)
	ListReceivedRequests(ctx context.Context, userID uint64) ([]response.FriendRequestResponse, error)
	IsFriend(ctx context.Context, userID, friendID uint64) (bool, error)
	AcceptRequest(ctx context.Context, item *model.FriendRequest) error
	RejectRequest(ctx context.Context, id uint64) error
	ListFriends(ctx context.Context, userID uint64) ([]response.FriendItemResponse, error)
}

type friendRepository struct {
	db *sqlx.DB
}

// NewFriendRepository 创建好友仓储。
// db 是全局复用的 sqlx 连接池，不是每次请求新建一个连接。
func NewFriendRepository(db *sqlx.DB) FriendRepository {
	return &friendRepository{db: db}
}

// CreateRequest 创建好友申请。
// item 里的 FromUserID/ToUserID/Message/Status 由 service 层提前准备好。
func (r *friendRepository) CreateRequest(ctx context.Context, item *model.FriendRequest) error {
	query := `
		INSERT INTO friend_requests (from_user_id, to_user_id, message, status)
		VALUES (?, ?, ?, ?)
	`
	result, err := r.db.ExecContext(ctx, query, item.FromUserID, item.ToUserID, item.Message, item.Status)
	if err != nil {
		return err
	}

	// LastInsertId 拿到刚插入记录的自增 ID，回填给 service/handler 返回。
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	item.ID = uint64(id)
	return nil
}

// FindPendingRequest 查询两个人之间是否已有待处理申请。
// 只查 status=Pending 的记录；已经同意/拒绝的历史申请不算“待处理申请”。
func (r *friendRepository) FindPendingRequest(ctx context.Context, fromUserID, toUserID uint64) (*model.FriendRequest, error) {
	var item model.FriendRequest

	query := `
			SELECT id, from_user_id, to_user_id, message, status, created_at, updated_at
			FROM friend_requests
			WHERE from_user_id = ? AND to_user_id = ? AND status = ?
			LIMIT 1
		`

	err := r.db.GetContext(ctx, &item, query, fromUserID, toUserID, model.FriendRequestPending)
	if err == sql.ErrNoRows {
		// go_book 的风格：查不到不是数据库错误，返回 nil, nil 给 service 判断。
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &item, nil
}

// FindRequestByID 根据申请 ID 查询。
// 同意/拒绝申请前，需要先把申请查出来，确认它属于当前登录用户。
func (r *friendRepository) FindRequestByID(ctx context.Context, id uint64) (*model.FriendRequest, error) {
	var item model.FriendRequest
	query := `
		SELECT id, from_user_id, to_user_id, message, status, created_at, updated_at
		FROM friend_requests
		WHERE id = ?
		LIMIT 1
	`
	err := r.db.GetContext(ctx, &item, query, id)
	if err == sql.ErrNoRows {
		// 查不到申请时不直接返回 ErrNotFound，业务错误统一由 service 层转换。
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &item, nil
}

// ListReceivedRequests 查询当前用户收到的好友申请。
// 这里查全部状态，前端可以展示“待处理/已同意/已拒绝”的历史记录。
// 如果第一版只想展示待处理申请，可以在 SQL 里追加 AND status = 1。
func (r *friendRepository) ListReceivedRequests(ctx context.Context, userID uint64) ([]response.FriendRequestResponse, error) {
	items := make([]response.FriendRequestResponse, 0)

	query := `
		SELECT
			fr.id,
			fr.from_user_id,
			from_user.nickname AS from_user_name,
			from_user.avatar_url AS from_user_avatar,
			fr.to_user_id,
			to_user.nickname AS to_user_name,
			fr.message,
			fr.status
		FROM friend_requests fr
		JOIN users from_user ON from_user.id = fr.from_user_id
		JOIN users to_user ON to_user.id = fr.to_user_id
		WHERE fr.to_user_id = ?
		ORDER BY fr.id DESC
	`
	if err := r.db.SelectContext(ctx, &items, query, userID); err != nil {
		return nil, err
	}
	return items, nil
}

// IsFriend 判断两个人是否已经是好友。
// friends 表里存的是双向关系，所以只查 userID -> friendID 这一条就够了。
func (r *friendRepository) IsFriend(ctx context.Context, userID, friendID uint64) (bool, error) {
	var count int

	query := `SELECT COUNT(*) FROM friends WHERE user_id = ? AND friend_id = ?`
	if err := r.db.GetContext(ctx, &count, query, userID, friendID); err != nil {
		return false, err
	}
	return count > 0, nil
}

// AcceptRequest 同意好友申请。
// 这里必须用事务：更新申请状态 + 写入双方好友关系，要么都成功，要么都失败。
func (r *friendRepository) AcceptRequest(ctx context.Context, item *model.FriendRequest) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	// 如果中途 return error，Rollback 会撤销事务。
	// 如果后面 Commit 成功，Rollback 再执行也不会影响已提交的数据。
	defer tx.Rollback()

	updateQuery := `
		UPDATE friend_requests
		SET status = ?
		WHERE id = ? AND status = ?
	`
	if _, err := tx.ExecContext(ctx, updateQuery, model.FriendRequestAccepted, item.ID, model.FriendRequestPending); err != nil {
		return err
	}

	// 好友关系存两条：
	// A 加 B 成功后，A 的好友列表要能看到 B，所以写 user_id=A, friend_id=B。
	// B 的好友列表也要能看到 A，所以再写 user_id=B, friend_id=A。
	// INSERT IGNORE 配合唯一索引 uniq_user_friend，避免重复插入时报错。
	insertQuery := `
		INSERT IGNORE INTO friends (user_id, friend_id, remark)
		VALUES (?, ?, ?), (?, ?, ?)
	`
	if _, err := tx.ExecContext(
		ctx,
		insertQuery,
		item.FromUserID, item.ToUserID, "",
		item.ToUserID, item.FromUserID, "",
	); err != nil {
		return err
	}
	return tx.Commit()
}

// RejectRequest 拒绝好友申请。
// 只允许把“待处理”的申请改成“已拒绝”，已处理过的申请不会被再次修改。
func (r *friendRepository) RejectRequest(ctx context.Context, id uint64) error {
	query := `
		UPDATE friend_requests
		SET status = ?
		WHERE id = ? AND status = ?
	`
	_, err := r.db.ExecContext(ctx, query, model.FriendRequestRejected, id, model.FriendRequestPending)
	return err
}

// ListFriends 查询好友列表，并关联 users 表拿好友资料。
// friends 表只存关系，用户昵称/头像/手机号在 users 表，所以这里需要 JOIN users。
func (r *friendRepository) ListFriends(ctx context.Context, userID uint64) ([]response.FriendItemResponse, error) {
	items := make([]response.FriendItemResponse, 0)

	query := `
		SELECT 
			u.id AS user_id,
			u.user_no,
			u.phone,
			u.nickname,
			u.avatar_url,
			f.remark
			FROM friends f
			JOIN users u ON u.id = f.friend_id
			WHERE f.user_id = ?
			ORDER BY f.id DESC
	`
	if err := r.db.SelectContext(ctx, &items, query, userID); err != nil {
		return nil, err
	}
	return items, nil
}
