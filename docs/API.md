# API Documentation

## Base URL
```
http://localhost:8080/api
```

## Authentication

All protected endpoints require a Bearer token in the Authorization header:
```
Authorization: Bearer <token>
```

## Endpoints

### Authentication

#### Register
```http
POST /api/auth/register
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123",
  "first_name": "John",
  "last_name": "Doe",
  "role": "client" | "freelancer"
}
```

**Response:**
```json
{
  "user": {
    "id": "uuid",
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "client"
  },
  "token": "jwt_token"
}
```

#### Login
```http
POST /api/auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123"
}
```

**Response:**
```json
{
  "user": {
    "id": "uuid",
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "client"
  },
  "token": "jwt_token"
}
```

### Projects

#### Create Project
```http
POST /api/projects
Authorization: Bearer <token>
Content-Type: application/json

{
  "title": "Website Development",
  "description": "Need a modern website",
  "type": "remote" | "onsite" | "hybrid",
  "budget": 5000.00,
  "currency": "USD",
  "deadline": "2024-12-31T00:00:00Z",
  "skills": ["React", "Node.js"],
  "category": "Web Development",
  "location": "New York, NY"
}
```

#### List Projects
```http
GET /api/projects?limit=20&offset=0&type=remote&status=open
Authorization: Bearer <token>
```

#### Get Project
```http
GET /api/projects/{id}
Authorization: Bearer <token>
```

#### List My Projects
```http
GET /api/projects/my?limit=20&offset=0
Authorization: Bearer <token>
```

#### Update Project
```http
PUT /api/projects/{id}
Authorization: Bearer <token>
Content-Type: application/json

{
  "title": "Updated Title",
  "status": "open" | "in_progress" | "completed" | "cancelled"
}
```

#### Delete Project
```http
DELETE /api/projects/{id}
Authorization: Bearer <token>
```

### Proposals

#### Create Proposal
```http
POST /api/proposals
Authorization: Bearer <token>
Content-Type: application/json

{
  "project_id": "uuid",
  "receiver_id": "uuid",
  "message": "I'm interested in this project",
  "proposed_price": 4500.00,
  "currency": "USD",
  "estimated_days": 30
}
```

#### List Proposals by Project
```http
GET /api/projects/{project_id}/proposals
Authorization: Bearer <token>
```

#### List My Proposals
```http
GET /api/proposals/my?type=sent|received&limit=20&offset=0
Authorization: Bearer <token>
```

#### Get Proposal
```http
GET /api/proposals/{id}
Authorization: Bearer <token>
```

#### Update Proposal Status
```http
PUT /api/proposals/{id}/status
Authorization: Bearer <token>
Content-Type: application/json

{
  "status": "accepted" | "rejected" | "withdrawn"
}
```

### Milestones

#### Create Milestone
```http
POST /api/milestones
Authorization: Bearer <token>
Content-Type: application/json

{
  "project_id": "uuid",
  "title": "Design Phase",
  "description": "Complete UI/UX design",
  "amount": 1500.00,
  "currency": "USD",
  "due_date": "2024-11-30T00:00:00Z",
  "order": 1
}
```

#### List Milestones by Project
```http
GET /api/projects/{project_id}/milestones
Authorization: Bearer <token>
```

#### Get Milestone
```http
GET /api/milestones/{id}
Authorization: Bearer <token>
```

#### Update Milestone
```http
PUT /api/milestones/{id}
Authorization: Bearer <token>
Content-Type: application/json

{
  "status": "pending" | "in_progress" | "completed" | "rejected",
  "title": "Updated Title"
}
```

#### Delete Milestone
```http
DELETE /api/milestones/{id}
Authorization: Bearer <token>
```

### Chat

#### Create Channel
```http
POST /api/chat/channels
Authorization: Bearer <token>
Content-Type: application/json

{
  "project_id": "uuid"
}
```

#### Get Channel Token
```http
GET /api/chat/channels/{channel_id}/token
Authorization: Bearer <token>
```

**Response:**
```json
{
  "token": "getstream_token",
  "user_id": "stream_user_id",
  "channel_id": "channel_id",
  "api_key": "getstream_api_key"
}
```

#### Send Message
```http
POST /api/chat/messages
Authorization: Bearer <token>
Content-Type: application/json

{
  "channel_id": "channel_id",
  "message": "Hello!"
}
```

#### Get Messages
```http
GET /api/chat/channels/{channel_id}/messages?limit=50
Authorization: Bearer <token>
```

### Video/Audio Calls

#### Create Call
```http
POST /api/calls
Authorization: Bearer <token>
Content-Type: application/json

{
  "project_id": "uuid",
  "type": "video" | "audio"
}
```

#### Get Call
```http
GET /api/calls/{call_id}
Authorization: Bearer <token>
```

#### Get Call Token
```http
GET /api/calls/{call_id}/token
Authorization: Bearer <token>
```

#### End Call
```http
POST /api/calls/{call_id}/end
Authorization: Bearer <token>
```

## Error Responses

All errors follow this format:
```json
{
  "error": "Error message"
}
```

**Status Codes:**
- `200` - Success
- `201` - Created
- `400` - Bad Request
- `401` - Unauthorized
- `403` - Forbidden
- `404` - Not Found
- `409` - Conflict
- `429` - Too Many Requests
- `500` - Internal Server Error

