# Freelance Platform Backend

A comprehensive backend service for a freelance marketplace connecting clients and freelancers with real-time communication capabilities.

## Features

- **Authentication**: Email/password signup and login with JWT tokens
- **Projects**: Create and manage job posts (remote, on-site, hybrid)
- **Proposals**: Exchange proposals between clients and freelancers
- **Milestones**: Break down projects into manageable milestones
- **Real-time Chat**: GetStream integration for project communication
- **Video/Audio Calls**: GetStream integration for video and audio calling
- **Soft Deletes**: All data uses soft deletes (no hard deletes)
- **Security**: JWT authentication, rate limiting, secure password hashing
- **API Documentation**: Comprehensive API documentation

## Tech Stack

- **Go 1.25+**
- **Gin** - HTTP web framework
- **GORM** - ORM for database operations
- **PostgreSQL** - Database
- **Redis** - Rate limiting
- **GetStream** - Real-time chat and video/audio calling
- **JWT** - Authentication tokens
- **Bcrypt** - Password hashing

## Prerequisites

- Go 1.25 or higher
- PostgreSQL 12+
- Redis (optional, for rate limiting)
- GetStream account (for chat and video features)

## Setup

1. **Clone the repository**
```bash
git clone <repository-url>
cd freelance-platform-backend
```

2. **Install dependencies**
```bash
go mod download
```

3. **Configure environment variables**
```bash
cp .env.example .env
# Edit .env with your configuration
```

4. **Set up PostgreSQL database**
```bash
createdb freelance_db
# Or use your preferred method
```

5. **Run migrations**
The database will auto-migrate on first run, or you can run:
```bash
go run cmd/api/main.go
```

6. **Start the server**
```bash
go run cmd/api/main.go
```

The server will start on `http://localhost:8080` (or the port specified in your `.env` file).

## API Documentation

See [docs/API.md](docs/API.md) for complete API documentation.

## Database Schema

See [docs/DATABASE_SCHEMA.md](docs/DATABASE_SCHEMA.md) for the complete database schema.

## Migration from PocketBase

To migrate data from PocketBase:

1. Export your PocketBase data as JSON
2. Run the migration script:
```bash
go run migrations/pocketbase_migration.go <path_to_export.json>
```

## Project Structure

```
.
├── cmd/
│   └── api/
│       └── main.go          # Application entry point
├── internal/
│   ├── auth/                # Authentication handlers and services
│   ├── chat/                # Chat service (GetStream)
│   ├── config/              # Configuration management
│   ├── milestones/          # Milestones handlers and models
│   ├── projects/            # Projects handlers and models
│   ├── proposals/           # Proposals handlers and models
│   ├── users/               # User models and repository
│   └── video/               # Video/audio call service (GetStream)
├── pkg/
│   ├── middleware/          # HTTP middleware (auth, rate limiting, logging)
│   └── utils/               # Utility functions
├── migrations/              # Database migration scripts
├── docs/                    # Documentation
└── go.mod                   # Go dependencies
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DATABASE_URL` | PostgreSQL connection string | - |
| `JWT_SECRET` | Secret key for JWT tokens | - |
| `JWT_EXPIRATION_HOURS` | JWT token expiration in hours | 24 |
| `GETSTREAM_API_KEY` | GetStream API key | - |
| `GETSTREAM_SECRET` | GetStream secret | - |
| `GETSTREAM_APP_ID` | GetStream app ID | - |
| `REDIS_URL` | Redis connection URL | redis://localhost:6379 |
| `PORT` | Server port | 8080 |
| `ENVIRONMENT` | Environment (development/production) | development |
| `RATE_LIMIT_RPS` | Rate limit requests per second | 100 |

## Security Features

- **Password Hashing**: Bcrypt with default cost
- **JWT Authentication**: Secure token-based authentication
- **Rate Limiting**: Redis-based rate limiting per IP
- **Soft Deletes**: No hard deletes, all data can be recovered
- **Input Validation**: Request validation using Gin bindings
- **SQL Injection Protection**: GORM parameterized queries
- **CORS**: Configure as needed for your frontend

## API Endpoints

### Authentication
- `POST /api/auth/register` - Register new user
- `POST /api/auth/login` - Login user

### Projects
- `POST /api/projects` - Create project
- `GET /api/projects` - List projects
- `GET /api/projects/my` - List my projects
- `GET /api/projects/:id` - Get project
- `PUT /api/projects/:id` - Update project
- `DELETE /api/projects/:id` - Delete project (soft)

### Proposals
- `POST /api/proposals` - Create proposal
- `GET /api/proposals/my` - List my proposals
- `GET /api/proposals/:id` - Get proposal
- `PUT /api/proposals/:id/status` - Update proposal status
- `GET /api/projects/:project_id/proposals` - List proposals for project

### Milestones
- `POST /api/milestones` - Create milestone
- `GET /api/milestones/:id` - Get milestone
- `PUT /api/milestones/:id` - Update milestone
- `DELETE /api/milestones/:id` - Delete milestone (soft)
- `GET /api/projects/:project_id/milestones` - List milestones for project

### Chat
- `POST /api/chat/channels` - Create chat channel
- `GET /api/chat/channels/:channel_id/token` - Get channel token
- `GET /api/chat/channels/:channel_id/messages` - Get messages
- `POST /api/chat/messages` - Send message

### Video/Audio Calls
- `POST /api/calls` - Create call
- `GET /api/calls/:call_id` - Get call
- `GET /api/calls/:call_id/token` - Get call token
- `POST /api/calls/:call_id/end` - End call

## Development

### Running Tests
```bash
go test ./...
```

### Building
```bash
go build -o bin/api cmd/api/main.go
```

### Running with Docker
```bash
docker-compose up
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Submit a pull request

## License

[Your License Here]

## Support

For issues and questions, please open an issue on GitHub.

