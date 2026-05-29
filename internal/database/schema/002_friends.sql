-- 好友申请表：记录谁向谁发起好友申请
CREATE TABLE IF NOT EXISTS friend_requests (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    -- 申请人用户 ID
    from_user_id BIGINT UNSIGNED NOT NULL,
    -- 接收人用户 ID
    to_user_id BIGINT UNSIGNED NOT NULL,
    -- 申请备注，例如“我是阿豪”
    message VARCHAR(255) NOT NULL DEFAULT '',
    -- 状态：1 待处理，2 已同意，3 已拒绝
    status TINYINT NOT NULL DEFAULT 1,

    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    INDEX idx_to_user_status (to_user_id, status),
    INDEX idx_from_user_status (from_user_id, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
