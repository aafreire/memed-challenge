-- Create csv_imports table
-- Tracks CSV file import status and progress

CREATE TABLE csv_imports (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    filename VARCHAR(255) NOT NULL,
    status VARCHAR(50) NOT NULL,
    total_rows INTEGER,
    processed_rows INTEGER DEFAULT 0,
    failed_rows INTEGER DEFAULT 0,
    error_details JSONB,
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    request_id VARCHAR(255)
);

-- Index for filtering by status (pending, processing, completed, failed)
CREATE INDEX idx_csv_imports_status ON csv_imports(status);

-- Index for ordering by creation date (most recent first)
CREATE INDEX idx_csv_imports_created_at ON csv_imports(created_at DESC);
