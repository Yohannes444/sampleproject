-- Migration to fix unique constraints for nullable fields
-- This migration ensures that unique constraints only apply to non-null values

-- Drop existing unique index on get_stream_user_id if it exists
DROP INDEX IF EXISTS idx_users_get_stream_user_id;

-- Create partial unique index that only applies to non-null values
CREATE UNIQUE INDEX idx_users_get_stream_user_id ON users(get_stream_user_id) 
WHERE get_stream_user_id IS NOT NULL AND get_stream_user_id != '';

-- Drop existing unique index on get_stream_channel_id if it exists  
DROP INDEX IF EXISTS idx_projects_get_stream_channel_id;

-- Create partial unique index that only applies to non-null values
CREATE UNIQUE INDEX idx_projects_get_stream_channel_id ON projects(get_stream_channel_id) 
WHERE get_stream_channel_id IS NOT NULL AND get_stream_channel_id != '';

