CREATE TABLE IF NOT EXISTS service_queues (
    id UUID PRIMARY KEY,
    name VARCHAR(120) NOT NULL,
    average_service_minutes DOUBLE PRECISION NOT NULL CHECK (average_service_minutes > 0),
    completed_count INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL
);
-- statement-breakpoint
CREATE TABLE IF NOT EXISTS tickets (
    id UUID PRIMARY KEY,
    queue_id UUID NOT NULL REFERENCES service_queues(id) ON DELETE CASCADE,
    customer_name VARCHAR(120) NOT NULL,
    priority SMALLINT NOT NULL DEFAULT 0 CHECK (priority BETWEEN 0 AND 3),
    status VARCHAR(20) NOT NULL CHECK (status IN ('waiting', 'serving', 'completed')),
    joined_at TIMESTAMPTZ NOT NULL,
    called_at TIMESTAMPTZ NULL,
    completed_at TIMESTAMPTZ NULL
);
-- statement-breakpoint
CREATE INDEX IF NOT EXISTS idx_tickets_queue_order ON tickets(queue_id, status, priority DESC, joined_at ASC);
