CREATE TABLE IF NOT EXISTS eg_sw_connection (
    id UUID PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    application_number TEXT NOT NULL,
    property_id TEXT NOT NULL,
    connection_type TEXT NOT NULL,
    road_type TEXT NOT NULL,
    road_cutting_area INTEGER NOT NULL,
    application_status TEXT NOT NULL,
    channel TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);
