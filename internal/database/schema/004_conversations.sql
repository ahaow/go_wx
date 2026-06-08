-- 会话表：一条记录代表一个聊天会话
-- 单聊和群聊都可以放在这里，第一版先做单聊
CREATE TABLE IF NOT EXISTS conversations (
    -- 会话ID
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    -- 会话类型：1 单聊，2 群聊
    type TINYINT NOT NULL DEFAULT 1,
    -- 单聊唯一键
    -- 单聊时，把两个用户 ID 按从小到大拼成一个 key，例如 1:2
    -- 这样 A->B 和 B->A 会命中同一个会话
    single_key VARCHAR(64) NOT NULL DEFAULT '',
    -- 最后一条消息 ID
    -- 用于会话列表展示最后一条消息
    last_message_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
    -- 最后一条消息时间
    -- 用于会话列表排序
    last_message_at DATETIME NULL,
     -- 会话状态：1 正常，2 禁用
    status TINYINT NOT NULL DEFAULT 1,

    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    -- 单聊会话唯一索引，避免重复创建 A-B 会话
    UNIQUE KEY uniq_single_key (single_key),
    -- 会话列表通常按最后消息时间倒序
    INDEX idx_last_message_at (last_message_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;