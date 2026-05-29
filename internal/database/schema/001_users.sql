-- 用户表：存放 App 用户的基础账号信息
CREATE TABLE IF NOT EXISTS users (
    -- 数据库自增主键, 内部使用
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    -- 对外展示/业务使用的用户编号，避免直接暴露数据库 id
    user_no VARCHAR(32) NOT NULL UNIQUE,
    -- 手机号，作为登录账号；第一版先用手机号登录
    phone VARCHAR(20) NOT NULL UNIQUE,
    -- 密码哈希值，不能存明文密码
    password_hash VARCHAR(255) NOT NULL,
    -- 用户昵称
    nickname VARCHAR(50) NOT NULL DEFAULT '',
    -- 用户头像地址，后面做图片上传后可以存对象存储 URL
    avatar_url VARCHAR(255) NOT NULL DEFAULT '',
    -- 用户状态：1 正常，2 禁用。后面后台封号会用到
    status TINYINT NOT NULL DEFAULT 1,
    -- 创建时间
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- 更新时间，数据变更时 MySQL 自动刷新
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
