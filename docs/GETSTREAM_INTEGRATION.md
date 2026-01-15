# GetStream Integration Guide

## Overview

This backend integrates GetStream for real-time chat and video/audio calling. The integration is structured but may require adjustments based on your GetStream SDK version.

## Setup

1. **Get GetStream Credentials**
   - Sign up at https://getstream.io
   - Create a new app
   - Get your API Key, Secret, and App ID
   - Add them to your `.env` file:
     ```
     GETSTREAM_API_KEY=your_api_key
     GETSTREAM_SECRET=your_secret
     GETSTREAM_APP_ID=your_app_id
     ```

2. **SDK Version**
   - Currently using `github.com/GetStream/stream-go2/v8`
   - The exact API methods may vary by version
   - Check GetStream Go SDK documentation for your version

## Chat Integration

### Files
- `internal/chat/service.go` - Chat service implementation
- `internal/chat/handlers.go` - HTTP handlers for chat endpoints
- `internal/chat/models.go` - Chat data models

### Key Methods
- `CreateOrGetUser()` - Creates or retrieves GetStream user
- `CreateChannel()` - Creates a chat channel for a project
- `GetChannelToken()` - Generates token for channel access
- `SendMessage()` - Sends a message to a channel
- `GetMessages()` - Retrieves messages from a channel

### API Adjustments Needed

The GetStream SDK API may require adjustments. Common patterns:

```go
// User management
client.Chat().UpsertUser(ctx, user)

// Channel operations
channel := client.Chat().Channel("messaging", channelID)
channel.Create(ctx, userID, data)
channel.SendMessage(ctx, message, userID)
channel.QueryMessages(ctx, query)

// Token generation
client.Chat().CreateToken(userID)
```

## Video/Audio Integration

### Files
- `internal/video/service.go` - Video/audio service implementation
- `internal/video/handlers.go` - HTTP handlers for call endpoints

### Key Methods
- `CreateCall()` - Creates a video or audio call
- `GetCall()` - Retrieves call details
- `EndCall()` - Ends an active call
- `GetCallToken()` - Generates token to join a call

### API Adjustments Needed

The GetStream Video API structure may vary. Common patterns:

```go
// Call creation
client.Video().CreateCall(ctx, callData)

// Call retrieval
client.Video().GetCall(ctx, callID)

// Call termination
client.Video().EndCall(ctx, callID)

// Token generation
client.Video().CreateToken(ctx, userID, callID)
```

## Testing

1. **Without GetStream** (Development)
   - The service will fail gracefully if credentials are not set
   - Chat and video endpoints will not be available
   - Other features will work normally

2. **With GetStream** (Production)
   - Ensure all credentials are set in `.env`
   - Test chat channel creation
   - Test message sending/receiving
   - Test video/audio call creation

## Frontend Integration

### Chat
1. Get channel token from `/api/chat/channels/{channel_id}/token`
2. Use GetStream client SDK in frontend
3. Connect to channel using token and channel ID

### Video/Audio
1. Create call via `/api/calls`
2. Get call token from `/api/calls/{call_id}/token`
3. Use GetStream video SDK in frontend
4. Join call using token and call ID

## Troubleshooting

### Common Issues

1. **"GetStream credentials not configured"**
   - Check `.env` file has all GetStream variables set
   - Restart the server after updating `.env`

2. **API method not found**
   - Check GetStream SDK version
   - Review GetStream Go SDK documentation
   - Adjust method calls in `service.go` files

3. **Token generation fails**
   - Verify API key and secret are correct
   - Check user ID format matches GetStream requirements

## Resources

- [GetStream Chat Documentation](https://getstream.io/chat/docs/)
- [GetStream Video Documentation](https://getstream.io/video/docs/)
- [GetStream Go SDK](https://github.com/GetStream/stream-go2)

