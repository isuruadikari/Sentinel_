-- Table to store connected server details and last seen status
CREATE TABLE IF NOT EXISTS servers (
    server_id VARCHAR(255) PRIMARY KEY,
    last_seen TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    status VARCHAR(50) DEFAULT 'Online'
);

-- Time-series table for system host metrics
CREATE TABLE IF NOT EXISTS system_metrics (
    id BIGSERIAL PRIMARY KEY,
    server_id VARCHAR(255) REFERENCES servers(server_id) ON DELETE CASCADE,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    cpu_usage_percent DOUBLE PRECISION,
    memory_total BIGINT,
    memory_used BIGINT,
    memory_free BIGINT,
    memory_available BIGINT,
    disk_total BIGINT,
    disk_used BIGINT,
    disk_free BIGINT
);

-- Time-series table for service/process metrics
CREATE TABLE IF NOT EXISTS service_metrics (
    id BIGSERIAL PRIMARY KEY,
    server_id VARCHAR(255) REFERENCES servers(server_id) ON DELETE CASCADE,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    service_name VARCHAR(255) NOT NULL,
    is_running BOOLEAN NOT NULL,
    cpu_usage_percent DOUBLE PRECISION,
    memory_used BIGINT
);

-- Indexes for efficient time-series queries
CREATE INDEX IF NOT EXISTS idx_system_metrics_server_time ON system_metrics(server_id, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_service_metrics_server_time ON service_metrics(server_id, timestamp DESC);