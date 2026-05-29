package repository

import (
	"context"
	"database/sql"
	"go_wx/internal/model"

	"github.com/jmoiron/sqlx"
)

// UserRepository 定义用户表的数据访问能力。
// service 层只依赖这个接口，不直接依赖 sqlx，后面测试或替换存储会更方便。
type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	FindByID(ctx context.Context, id uint64) (*model.User, error)
	FindByPhone(ctx context.Context, phone string) (*model.User, error)
}

type userRepository struct {
	db *sqlx.DB
}

// NewUserRepository 创建用户仓储实例。
func NewUserRepository(db *sqlx.DB) UserRepository {
	return &userRepository{db: db}
}

// Create 创建用户。
// 注意：这里不做“手机号是否存在”“密码加密”等业务逻辑，只负责写数据库。
func (r *userRepository) Create(ctx context.Context, user *model.User) error {
	query := `
		INSERT INTO users (user_no, phone, password_hash, nickname, avatar_url, status)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	result, err := r.db.ExecContext(ctx, query, user.UserNo, user.Phone, user.PasswordHash, user.Nickname, user.AvatarURL, user.Status)
	if err != nil {
		return err
	}

	// 拿到 MySQL 自增主键。
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	// 再查一次数据库，回填 created_at、updated_at 等字段。
	created, err := r.FindByID(ctx, uint64(id))
	if err != nil {
		return err
	}
	if created != nil {
		*user = *created
	}

	return nil
}

// FindByID 根据用户 ID 查询用户。
// 查不到返回 nil, nil，让 service 层决定转换成什么业务错误。
func (r *userRepository) FindByID(ctx context.Context, id uint64) (*model.User, error) {
	var user model.User
	query := `
		SELECT id, user_no, phone, password_hash, nickname, avatar_url, status, created_at, updated_at
		FROM users
		WHERE id = ?
		LIMIT 1
	`

	if err := r.db.GetContext(ctx, &user, query, id); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// FindByPhone 根据手机号查询用户。
// 注册时用来查重，登录时用来取密码哈希。
func (r *userRepository) FindByPhone(ctx context.Context, phone string) (*model.User, error) {
	var user model.User
	query := `
		SELECT id, user_no, phone, password_hash, nickname, avatar_url, status, created_at, updated_at
		FROM users
		WHERE phone = ?
		LIMIT 1
	`
	if err := r.db.GetContext(ctx, &user, query, phone); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}
