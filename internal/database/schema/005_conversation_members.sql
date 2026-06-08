-- 会话成员表：记录哪些用户属于某个会话
-- 单聊会有两条成员记录，群聊会有多条成员记录
CREATE TABLE IF NOT EXISTS conversation_members (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,

    -- 会话 ID，对应 conversations.id
    conversation_id BIGINT UNSIGNED NOT NULL,

    -- 成员用户 ID，对应 users.id
    user_id BIGINT UNSIGNED NOT NULL,

    -- 成员角色：1 普通成员，2 群主，3 管理员
    -- 单聊第一版都用 1
    role TINYINT NOT NULL DEFAULT 1,

    -- 最后已读消息 ID
    -- 打开聊天页时更新它，用来计算未读数
    last_read_message_id BIGINT UNSIGNED NOT NULL DEFAULT 0,

    -- 是否静音：0 不静音，1 静音
    muted TINYINT NOT NULL DEFAULT 0,

    -- 成员状态：1 正常，2 已退出/删除
    status TINYINT NOT NULL DEFAULT 1,

    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    -- 一个用户在一个会话里只能有一条成员记录
    UNIQUE KEY uniq_conversation_user (conversation_id, user_id),

    -- 查询用户的会话列表会用到
    INDEX idx_user_id (user_id),

    -- 查询会话成员会用到
    INDEX idx_conversation_id (conversation_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;