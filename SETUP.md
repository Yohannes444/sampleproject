# Setup and Running Instructions

## Prerequisites

1. **Go 1.25+** installed
2. **PostgreSQL** database running
3. **Redis** (optional, for rate limiting)

## Quick Start

### 1. Install Dependencies

```bash
go mod download
```

### 2. Setup Environment Variables

Create a `.env` file in the root directory:

```bash
cp .env.example .env
```

Edit `.env` with your configuration:

```env
# Database
DATABASE_URL=postgres://user:password@localhost:5432/freelance_db?sslmode=disable

# JWT
JWT_SECRET=your-secret-key-change-in-production-min-32-chars
JWT_EXPIRATION_HOURS=24

# GetStream (optional for chat/video)
GETSTREAM_API_KEY=your_getstream_api_key
GETSTREAM_SECRET=your_getstream_secret
GETSTREAM_APP_ID=your_getstream_app_id

# Redis (optional)
REDIS_URL=redis://localhost:6379

# Server
PORT=8080
ENVIRONMENT=development

# Rate Limiting
RATE_LIMIT_RPS=100
```

### 3. Create Database

```bash
# Using psql
createdb freelance_db

# Or using SQL
psql -U postgres
CREATE DATABASE freelance_db;
```

### 4. Run the Application

```bash
go run cmd/api/main.go
```

The server will start on `http://localhost:8080` (or your configured PORT).

### 5. Verify It's Running

```bash
curl http://localhost:8080/health
```

You should get:
```json
{"status":"ok"}
```

## Testing with Postman

### Import Collection

1. Open Postman
2. Click **Import** button (top left)
3. Select **File** tab
4. Choose `postman_collection.json` from the project root
5. Click **Import**

### Configure Variables

The collection comes with pre-configured variables:
- `base_url` - Already set to `http://localhost:8080`
- `auth_token` - Auto-populated after login/register
- `freelancer_token` - Auto-populated after freelancer registration

### Testing Workflow

**Step 1: Health Check**
- Run "Health Check" request to verify server is running
- Should return: `{"status":"ok"}`

**Step 2: Register Users**
- Run "Register" to create a client account
  - Token is automatically saved to `auth_token` variable
  - User ID is automatically saved
- Run "Register Freelancer" to create a freelancer account
  - Token is automatically saved to `freelancer_token` variable

**Step 3: Create Project**
- Run "Create Project" (uses client token automatically)
- Copy the `id` from the response
- Update the `project_id` variable in collection variables, or use it directly in subsequent requests

**Step 4: Create Proposal**
- Run "Create Proposal" (uses freelancer token)
- Set `project_id` and `receiver_id` in the request body
- Copy the `id` from response for later use

**Step 5: Accept/Reject Proposal**
- Run "Accept Proposal" or "Reject Proposal"
- Use the `proposal_id` from Step 4

**Step 6: Create Milestones**
- Run "Create Milestone"
- Set `project_id` in request body
- Multiple milestones can be created for the same project

**Step 7: Test Chat (Requires GetStream)**
- Run "Create Channel" with a `project_id`
- Run "Get Channel Token" to get access token
- Run "Send Message" and "Get Messages"

**Step 8: Test Video/Audio Calls (Requires GetStream)**
- Run "Create Call" with `project_id` and `type` (video/audio)
- Run "Get Call Token" to join the call
- Run "End Call" when done

### Manual Token Management

If automatic token saving doesn't work:
1. After login/register, copy the `token` from response
2. Go to Collection → Variables
3. Set `auth_token` or `freelancer_token` value
4. All subsequent requests will use this token

## Common Issues

### Database Connection Error
- Check PostgreSQL is running: `pg_isready`
- Verify DATABASE_URL in `.env` is correct
- Ensure database exists

### Port Already in Use
- Change PORT in `.env` to a different port
- Or stop the process using port 8080

### GetStream Errors
- Chat and video endpoints will not work without GetStream credentials
- Other endpoints will work fine
- See `docs/GETSTREAM_INTEGRATION.md` for setup

### Redis Connection Error
- Rate limiting will not work without Redis
- Application will still run, just with a warning
- Install Redis or remove Redis requirement

### Go Module Errors
- Run `go mod tidy` to fix dependency issues
- Ensure Go version is 1.25 or higher: `go version`

### Migration Errors
- Database tables are auto-created on first run
- If you see migration errors, check database connection
- Ensure PostgreSQL user has CREATE TABLE permissions

## Development Tips

### Hot Reload (Optional)

For development with auto-reload, install `air`:
```bash
go install github.com/cosmtrek/air@latest
```

Then run:
```bash
air
```

### View Logs

The application logs to stdout. For production, redirect to a file:
```bash
go run cmd/api/main.go > app.log 2>&1
```

### Database Migrations

Migrations run automatically on startup. To reset the database:
```bash
# Drop and recreate
dropdb freelance_db
createdb freelance_db
# Restart the application
```

## Production Deployment

### Environment Variables

For production, ensure:
- `ENVIRONMENT=production`
- Strong `JWT_SECRET` (at least 32 characters)
- Secure `DATABASE_URL` with SSL enabled
- All GetStream credentials configured
- Redis configured for rate limiting

### Build Binary

```bash
go build -o bin/api cmd/api/main.go
./bin/api
```

### Docker (Optional)

Create a `Dockerfile`:
```dockerfile
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o api cmd/api/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/api .
CMD ["./api"]
```

