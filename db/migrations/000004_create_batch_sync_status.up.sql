CREATE TABLE IF NOT EXISTS batch_sync_status (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    network_id BIGINT NOT NULL DEFAULT 0 COMMENT '网络ID',
    status ENUM('pending', 'processing', 'completed', 'failed') NOT NULL DEFAULT 'pending' COMMENT '状态',
    from_block BIGINT NOT NULL DEFAULT 0 COMMENT '开始区块',
    to_block BIGINT NOT NULL DEFAULT 0 COMMENT '结束区块',
    filter_config JSON NOT NULL COMMENT '定义本次批量查询的过滤配置策略,用于生成eth_getLogs的参数',
    retry_count INT NOT NULL DEFAULT 0 COMMENT '重试次数',
    error_message TEXT COMMENT '错误信息',
    created_at DATETIME DEFAULT NULL COMMENT '创建时间',
    updated_at DATETIME DEFAULT NULL COMMENT '更新时间',
    deleted_at DATETIME DEFAULT NULL COMMENT '删除时间',
    created_uid BIGINT NOT NULL DEFAULT 0 COMMENT '创建者ID',
    updated_uid BIGINT NOT NULL DEFAULT 0 COMMENT '更新者ID',
    deleted_uid BIGINT NOT NULL DEFAULT 0 COMMENT '删除者ID',
    INDEX idx_network_status (network_id, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='批次同步状态跟踪表，用于监控和管理区块同步任务';