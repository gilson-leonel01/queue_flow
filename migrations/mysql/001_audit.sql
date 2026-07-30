CREATE TABLE IF NOT EXISTS audit_events (
    id CHAR(36) PRIMARY KEY,
    service VARCHAR(60) NOT NULL,
    event_type VARCHAR(100) NOT NULL,
    aggregate_id VARCHAR(100) NOT NULL,
    payload JSON NOT NULL,
    occurred_at DATETIME(6) NOT NULL,
    INDEX idx_audit_event_type_time (event_type, occurred_at),
    INDEX idx_audit_aggregate (aggregate_id)
) ENGINE=InnoDB;
