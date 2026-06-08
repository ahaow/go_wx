-- 消息表：存储聊天消息
CREATE TABLE IF NOT EXISTS messages (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,

    -- 会话 ID，对应 conversations.id
    conversation_id BIGINT UNSIGNED NOT NULL,

    -- 发送人用户 ID
    sender_id BIGINT UNSIGNED NOT NULL,

    -- 客户端消息 ID
    -- Flutter 发送前生成，用于网络重试时防止重复插入
    client_msg_id VARCHAR(64) NOT NULL,

    -- 消息类型：1 文本，2 图片，3 语音
    msg_type TINYINT NOT NULL DEFAULT 1,

    -- 文本内容
    -- 文本消息用这个字段
    content TEXT NULL,

    -- 媒体文件 URL
    -- 图片、语音消息用这个字段
    media_url VARCHAR(255) NOT NULL DEFAULT '',

    -- 语音时长，单位秒
    -- 非语音消息保持 0
    duration INT NOT NULL DEFAULT 0,

    -- 消息状态：1 正常，2 撤回，3 删除
    status TINYINT NOT NULL DEFAULT 1,

    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    -- 防止同一个用户因为网络重试重复发同一条消息
    UNIQUE KEY uniq_sender_client_msg (sender_id, client_msg_id),

    -- 查询某个会话的历史消息会用到
    INDEX idx_conversation_id_id (conversation_id, id),

    -- 查询用户发送过的消息时会用到
    INDEX idx_sender_id (sender_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;