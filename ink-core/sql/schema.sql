CREATE DATABASE IF NOT EXISTS ink_monitor DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE ink_monitor;

CREATE TABLE IF NOT EXISTS nodes (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(128) NOT NULL,
    location VARCHAR(256),
    status ENUM('online', 'offline', 'error') DEFAULT 'offline',
    last_heartbeat BIGINT,
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS sensors (
    id VARCHAR(64) PRIMARY KEY,
    node_id VARCHAR(64) NOT NULL,
    position_x DOUBLE NOT NULL,
    position_y DOUBLE NOT NULL,
    name VARCHAR(128),
    created_at BIGINT NOT NULL,
    FOREIGN KEY (node_id) REFERENCES nodes(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS temperature_readings (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    sensor_id VARCHAR(64) NOT NULL,
    node_id VARCHAR(64) NOT NULL,
    temperature DOUBLE NOT NULL,
    position_x DOUBLE NOT NULL,
    position_y DOUBLE NOT NULL,
    timestamp BIGINT NOT NULL,
    INDEX idx_sensor_timestamp (sensor_id, timestamp),
    INDEX idx_node_timestamp (node_id, timestamp),
    INDEX idx_timestamp (timestamp),
    FOREIGN KEY (sensor_id) REFERENCES sensors(id) ON DELETE CASCADE,
    FOREIGN KEY (node_id) REFERENCES nodes(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT INTO nodes (id, name, location, status, created_at, updated_at) 
VALUES ('node-001', '一号烧烟房', '东厢房-集烟盅A', 'online', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000)
ON DUPLICATE KEY UPDATE updated_at = UNIX_TIMESTAMP() * 1000;

INSERT INTO sensors (id, node_id, position_x, position_y, name, created_at) VALUES
('sensor-top-left', 'node-001', 50, 50, '左上温度传感器', UNIX_TIMESTAMP() * 1000),
('sensor-top-center', 'node-001', 150, 50, '上中温度传感器', UNIX_TIMESTAMP() * 1000),
('sensor-top-right', 'node-001', 250, 50, '右上温度传感器', UNIX_TIMESTAMP() * 1000),
('sensor-middle-left', 'node-001', 50, 150, '左中温度传感器', UNIX_TIMESTAMP() * 1000),
('sensor-center', 'node-001', 150, 150, '中心温度传感器', UNIX_TIMESTAMP() * 1000),
('sensor-middle-right', 'node-001', 250, 150, '右中温度传感器', UNIX_TIMESTAMP() * 1000),
('sensor-bottom-left', 'node-001', 50, 250, '左下温度传感器', UNIX_TIMESTAMP() * 1000),
('sensor-bottom-center', 'node-001', 150, 250, '下中温度传感器', UNIX_TIMESTAMP() * 1000),
('sensor-bottom-right', 'node-001', 250, 250, '右下温度传感器', UNIX_TIMESTAMP() * 1000)
ON DUPLICATE KEY UPDATE node_id = node_id;

CREATE TABLE IF NOT EXISTS tea_seed_batches (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    node_id VARCHAR(64) NOT NULL,
    batch_number INT NOT NULL,
    batch_weight DOUBLE DEFAULT 0,
    char_area_ratio DOUBLE NOT NULL DEFAULT 0,
    char_area_threshold DOUBLE NOT NULL DEFAULT 15.0,
    is_over_limit BOOLEAN DEFAULT FALSE,
    status ENUM('processing', 'completed', 'cancelled') DEFAULT 'processing',
    start_time BIGINT NOT NULL,
    end_time BIGINT,
    created_at BIGINT NOT NULL,
    INDEX idx_node_batch (node_id, batch_number),
    INDEX idx_node_created (node_id, created_at),
    FOREIGN KEY (node_id) REFERENCES nodes(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS damper_controls (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    node_id VARCHAR(64) NOT NULL,
    auto_mode_enabled BOOLEAN DEFAULT FALSE,
    current_opening DOUBLE NOT NULL DEFAULT 100.0,
    target_opening DOUBLE NOT NULL DEFAULT 100.0,
    min_opening DOUBLE NOT NULL DEFAULT 20.0,
    max_opening DOUBLE NOT NULL DEFAULT 100.0,
    step_down DOUBLE NOT NULL DEFAULT 10.0,
    step_up DOUBLE NOT NULL DEFAULT 5.0,
    consecutive_over_limit_count INT NOT NULL DEFAULT 0,
    consecutive_over_limit_threshold INT NOT NULL DEFAULT 3,
    last_action VARCHAR(32),
    last_action_reason TEXT,
    last_action_time BIGINT,
    last_signal_sent_time BIGINT,
    last_signal_result VARCHAR(64),
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    INDEX idx_node (node_id),
    FOREIGN KEY (node_id) REFERENCES nodes(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS damper_action_logs (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    node_id VARCHAR(64) NOT NULL,
    action_type ENUM('open', 'close', 'hold', 'auto_on', 'auto_off') NOT NULL,
    from_opening DOUBLE NOT NULL,
    to_opening DOUBLE NOT NULL,
    reason VARCHAR(256) NOT NULL,
    consecutive_count INT,
    batch_ids VARCHAR(256),
    signal_sent BOOLEAN DEFAULT FALSE,
    signal_result VARCHAR(64),
    operator VARCHAR(64),
    created_at BIGINT NOT NULL,
    INDEX idx_node_time (node_id, created_at),
    FOREIGN KEY (node_id) REFERENCES nodes(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT INTO damper_controls (
    node_id, auto_mode_enabled, current_opening, target_opening, 
    min_opening, max_opening, step_down, step_up,
    consecutive_over_limit_threshold, created_at, updated_at
) VALUES (
    'node-001', FALSE, 100.0, 100.0,
    20.0, 100.0, 10.0, 5.0,
    3, UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000
) ON DUPLICATE KEY UPDATE updated_at = UNIX_TIMESTAMP() * 1000;
