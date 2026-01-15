# Database Schema

## Overview

All tables use soft deletes (via `deleted_at` column) and include standard timestamps (`created_at`, `updated_at`).

## Tables

### users

Stores user accounts (clients and freelancers).

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PRIMARY KEY | Unique identifier |
| email | VARCHAR | UNIQUE, NOT NULL | User email address |
| password_hash | VARCHAR | NOT NULL | Bcrypt hashed password |
| first_name | VARCHAR | NOT NULL | User's first name |
| last_name | VARCHAR | NOT NULL | User's last name |
| role | VARCHAR(20) | NOT NULL, DEFAULT 'client' | User role: client, freelancer, admin |
| phone | VARCHAR | | Phone number |
| avatar_url | VARCHAR | | Profile picture URL |
| bio | TEXT | | User biography |
| is_email_verified | BOOLEAN | DEFAULT false | Email verification status |
| last_login_at | TIMESTAMP | | Last login timestamp |
| get_stream_user_id | VARCHAR | UNIQUE | GetStream user identifier |
| created_at | TIMESTAMP | NOT NULL | Creation timestamp |
| updated_at | TIMESTAMP | NOT NULL | Update timestamp |
| deleted_at | TIMESTAMP | | Soft delete timestamp |

**Indexes:**
- `idx_users_email` on `email`
- `idx_users_get_stream_user_id` on `get_stream_user_id`

### projects

Stores project/job postings.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PRIMARY KEY | Unique identifier |
| client_id | UUID | NOT NULL, FK → users.id | Project owner |
| title | VARCHAR | NOT NULL | Project title |
| description | TEXT | NOT NULL | Project description |
| type | VARCHAR(20) | NOT NULL | Project type: remote, onsite, hybrid |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'draft' | Status: draft, open, in_progress, completed, cancelled |
| budget | DECIMAL(10,2) | | Project budget |
| currency | VARCHAR(3) | DEFAULT 'USD' | Currency code |
| deadline | TIMESTAMP | | Project deadline |
| skills | TEXT[] | | Required skills array |
| category | VARCHAR | | Project category |
| location | VARCHAR | | Project location |
| freelancer_id | UUID | FK → users.id | Assigned freelancer |
| started_at | TIMESTAMP | | Project start date |
| completed_at | TIMESTAMP | | Project completion date |
| get_stream_channel_id | VARCHAR | UNIQUE | GetStream channel identifier |
| created_at | TIMESTAMP | NOT NULL | Creation timestamp |
| updated_at | TIMESTAMP | NOT NULL | Update timestamp |
| deleted_at | TIMESTAMP | | Soft delete timestamp |

**Indexes:**
- `idx_projects_client_id` on `client_id`
- `idx_projects_freelancer_id` on `freelancer_id`
- `idx_projects_get_stream_channel_id` on `get_stream_channel_id`

### proposals

Stores proposals sent between clients and freelancers.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PRIMARY KEY | Unique identifier |
| project_id | UUID | NOT NULL, FK → projects.id | Related project |
| sender_id | UUID | NOT NULL, FK → users.id | Proposal sender |
| receiver_id | UUID | NOT NULL, FK → users.id | Proposal receiver |
| message | TEXT | NOT NULL | Proposal message |
| proposed_price | DECIMAL(10,2) | | Proposed price |
| currency | VARCHAR(3) | DEFAULT 'USD' | Currency code |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'sent' | Status: sent, accepted, rejected, withdrawn |
| estimated_days | INTEGER | | Estimated completion days |
| responded_at | TIMESTAMP | | Response timestamp |
| created_at | TIMESTAMP | NOT NULL | Creation timestamp |
| updated_at | TIMESTAMP | NOT NULL | Update timestamp |
| deleted_at | TIMESTAMP | | Soft delete timestamp |

**Indexes:**
- `idx_proposals_project_id` on `project_id`
- `idx_proposals_sender_id` on `sender_id`
- `idx_proposals_receiver_id` on `receiver_id`

### milestones

Stores project milestones.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PRIMARY KEY | Unique identifier |
| project_id | UUID | NOT NULL, FK → projects.id | Related project |
| title | VARCHAR | NOT NULL | Milestone title |
| description | TEXT | | Milestone description |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'pending' | Status: pending, in_progress, completed, rejected |
| amount | DECIMAL(10,2) | | Milestone amount |
| currency | VARCHAR(3) | DEFAULT 'USD' | Currency code |
| due_date | TIMESTAMP | | Milestone due date |
| completed_at | TIMESTAMP | | Completion timestamp |
| order | INTEGER | DEFAULT 0 | Display order |
| created_at | TIMESTAMP | NOT NULL | Creation timestamp |
| updated_at | TIMESTAMP | NOT NULL | Update timestamp |
| deleted_at | TIMESTAMP | | Soft delete timestamp |

**Indexes:**
- `idx_milestones_project_id` on `project_id`

### chat_messages

Stores chat messages (backup/local storage).

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PRIMARY KEY | Unique identifier |
| project_id | UUID | NOT NULL, FK → projects.id | Related project |
| sender_id | UUID | NOT NULL, FK → users.id | Message sender |
| get_stream_message_id | VARCHAR | UNIQUE | GetStream message identifier |
| content | TEXT | | Message content |
| message_type | VARCHAR(20) | DEFAULT 'text' | Message type |
| sent_at | TIMESTAMP | NOT NULL | Send timestamp |
| created_at | TIMESTAMP | NOT NULL | Creation timestamp |
| updated_at | TIMESTAMP | NOT NULL | Update timestamp |
| deleted_at | TIMESTAMP | | Soft delete timestamp |

**Indexes:**
- `idx_chat_messages_project_id` on `project_id`
- `idx_chat_messages_sender_id` on `sender_id`
- `idx_chat_messages_get_stream_message_id` on `get_stream_message_id`

### chat_channels

Stores chat channel mappings.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PRIMARY KEY | Unique identifier |
| project_id | UUID | NOT NULL, UNIQUE, FK → projects.id | Related project |
| get_stream_channel_id | VARCHAR | UNIQUE, NOT NULL | GetStream channel identifier |
| client_id | UUID | NOT NULL, FK → users.id | Client user |
| freelancer_id | UUID | NOT NULL, FK → users.id | Freelancer user |
| created_at | TIMESTAMP | NOT NULL | Creation timestamp |
| updated_at | TIMESTAMP | NOT NULL | Update timestamp |
| deleted_at | TIMESTAMP | | Soft delete timestamp |

**Indexes:**
- `idx_chat_channels_project_id` on `project_id` (UNIQUE)
- `idx_chat_channels_get_stream_channel_id` on `get_stream_channel_id` (UNIQUE)

## Relationships

```
users (1) ──< (many) projects (client_id)
users (1) ──< (many) projects (freelancer_id)
projects (1) ──< (many) proposals
users (1) ──< (many) proposals (sender_id)
users (1) ──< (many) proposals (receiver_id)
projects (1) ──< (many) milestones
projects (1) ──< (many) chat_messages
users (1) ──< (many) chat_messages
projects (1) ──< (1) chat_channels
users (1) ──< (many) chat_channels (client_id)
users (1) ──< (many) chat_channels (freelancer_id)
```

## Soft Delete Behavior

All tables implement soft deletes using GORM's `DeletedAt` field. When a record is "deleted":
- The `deleted_at` timestamp is set
- The record is excluded from normal queries
- The record can be recovered by setting `deleted_at` to NULL
- Hard deletes are not performed through the application

## Notes

- All UUIDs are generated using PostgreSQL's `gen_random_uuid()` function
- Timestamps are stored in UTC
- Foreign key constraints ensure referential integrity
- Indexes are created automatically by GORM for foreign keys and unique fields

