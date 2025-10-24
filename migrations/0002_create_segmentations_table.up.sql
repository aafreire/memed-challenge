-- Create segmentations table
-- Stores user segmentation data from CSV imports

CREATE TABLE segmentations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id INTEGER NOT NULL,
    segmentation_type VARCHAR(100) NOT NULL,
    segmentation_name VARCHAR(255) NOT NULL,
    data JSONB NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    request_id VARCHAR(255)
);

-- Performance indexes
-- Fast user lookup (main query pattern: GET /users/{user_id}/segmentations)
CREATE INDEX idx_segmentations_user_id ON segmentations(user_id);

-- Fast filtering by type
CREATE INDEX idx_segmentations_type ON segmentations(segmentation_type);

-- Composite index for user + type queries with ordering
CREATE INDEX idx_segmentations_user_type ON segmentations(user_id, segmentation_type);

-- JSONB GIN index for future advanced queries on data field
CREATE INDEX idx_segmentations_data_gin ON segmentations USING GIN(data);
