DROP TABLE IF EXISTS alert_instances;
DROP TABLE IF EXISTS alerts;

CREATE TABLE alerts (
    id TEXT PRIMARY KEY,
    fingerprint TEXT NOT NULL,
    vendor TEXT NOT NULL,
    name TEXT NOT NULL,
    labels TEXT,
    created_at TIMESTAMP WITH TIME ZONE,
    updated_at TIMESTAMP WITH TIME ZONE
);

CREATE UNIQUE INDEX idx_alerts_fingerprint ON alerts(fingerprint);
CREATE INDEX idx_alerts_vendor ON alerts(vendor);

CREATE TABLE alert_instances (
    id TEXT PRIMARY KEY,
    alert_id TEXT NOT NULL REFERENCES alerts(id) ON DELETE CASCADE,
    status TEXT,
    severity TEXT,
    description TEXT,
    annotations TEXT,
    starts_at TIMESTAMP WITH TIME ZONE NOT NULL,
    ends_at TIMESTAMP WITH TIME ZONE,
    received_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_instances_alert_id ON alert_instances(alert_id);
CREATE INDEX idx_instances_status ON alert_instances(status);
CREATE INDEX idx_instances_starts_at ON alert_instances(starts_at);

-- Grant Privileges
GRANT ALL PRIVILEGES ON TABLE alerts TO beepmon;
GRANT ALL PRIVILEGES ON TABLE alert_instances TO beepmon;