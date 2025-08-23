CREATE TABLE IF NOT EXISTS contract_abis (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    network_id BIGINT NOT NULL DEFAULT 0 COMMENT '网络ID',
    contract_name VARCHAR(255) NOT NULL DEFAULT '' COMMENT '合约名称',
    contract_address VARCHAR(255) NOT NULL DEFAULT '' COMMENT '合约地址',
    implementation_address VARCHAR(255) NOT NULL DEFAULT '' COMMENT '实现合约地址',
    abi JSON NOT NULL COMMENT 'ABI',
    created_at DATETIME DEFAULT NULL COMMENT '创建时间',
    updated_at DATETIME DEFAULT NULL COMMENT '更新时间',
    deleted_at DATETIME DEFAULT NULL COMMENT '删除时间',
    created_uid BIGINT NOT NULL DEFAULT 0 COMMENT '创建者ID',
    updated_uid BIGINT NOT NULL DEFAULT 0 COMMENT '更新者ID',
    deleted_uid BIGINT NOT NULL DEFAULT 0 COMMENT '删除者ID',
    UNIQUE KEY uni_network_address (network_id, contract_address)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='合约ABI表';