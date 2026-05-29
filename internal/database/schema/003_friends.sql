-- 好友关系表：同意申请后写入两条记录，方便双方查询好友列表
CREATE TABLE IF NOT EXISTS friends (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,

    -- 当前用户
    user_id BIGINT UNSIGNED NOT NULL,

    -- 好友用户
    friend_id BIGINT UNSIGNED NOT NULL,

    -- 给好友设置的备注，第一版可以先为空
    remark VARCHAR(50) NOT NULL DEFAULT '',

    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    UNIQUE KEY uniq_user_friend (user_id, friend_id),
    INDEX idx_friend_id (friend_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
