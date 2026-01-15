import { useEffect, useState } from 'react'
import { useParams, useNavigate, Link } from 'react-router-dom'
import { StreamChat } from 'stream-chat'
import {
  Chat,
  Channel,
  ChannelHeader,
  MessageList,
  MessageInput,
  Thread,
  Window,
} from 'stream-chat-react'
import { chatAPI } from '../api/chat'
import { useAuth } from '../contexts/AuthContext'
import 'stream-chat-react/dist/css/index.css'

function ChatPage() {
  const { id } = useParams()
  const navigate = useNavigate()
  const { user } = useAuth()
  const [chatClient, setChatClient] = useState(null)
  const [channel, setChannel] = useState(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    initializeChat()
    return () => {
      if (chatClient) {
        chatClient.disconnectUser()
      }
    }
  }, [id])

  const initializeChat = async () => {
    try {
      // First, get the project to retrieve the channel ID
      const { projectsAPI } = await import('../api/projects')
      const project = await projectsAPI.get(id)
      
      if (!project.get_stream_channel_id) {
        throw new Error('Chat channel not created. Please create a chat channel from the project page first.')
      }

      const channelId = project.get_stream_channel_id

      // Get channel token from backend
      const tokenData = await chatAPI.getChannelToken(channelId)
      
      if (!tokenData.api_key || !tokenData.token || !tokenData.user_id) {
        throw new Error('Missing chat configuration')
      }

      // Initialize Stream Chat client
      const client = StreamChat.getInstance(tokenData.api_key)
      
      await client.connectUser(
        {
          id: tokenData.user_id,
          name: `${user.first_name} ${user.last_name}`,
        },
        tokenData.token
      )

      setChatClient(client)

      // Get or create channel using the channel ID from the project
      const channelInstance = client.channel('messaging', channelId)
      
      await channelInstance.watch()
      setChannel(channelInstance)
    } catch (error) {
      console.error('Failed to initialize chat:', error)
      setError(error.response?.data?.error || error.message || 'Failed to initialize chat. Make sure the chat channel is created.')
    } finally {
      setLoading(false)
    }
  }

  if (loading) {
    return (
      <div className="container">
        <div className="loading">Loading chat...</div>
      </div>
    )
  }

  if (error) {
    return (
      <div className="container">
        <div className="card">
          <div className="error">{error}</div>
          <Link to={`/projects/${id}`} className="btn btn-secondary" style={{ marginTop: '20px' }}>
            Back to Project
          </Link>
        </div>
      </div>
    )
  }

  if (!chatClient || !channel) {
    return (
      <div className="container">
        <div className="card">
          <div className="error">Chat not available</div>
          <Link to={`/projects/${id}`} className="btn btn-secondary" style={{ marginTop: '20px' }}>
            Back to Project
          </Link>
        </div>
      </div>
    )
  }

  return (
    <div style={{ height: 'calc(100vh - 80px)', display: 'flex', flexDirection: 'column' }}>
      <div style={{ padding: '10px 20px', background: '#2c3e50', color: 'white', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <Link to={`/projects/${id}`} style={{ color: 'white', textDecoration: 'none' }}>
          ← Back to Project
        </Link>
        <div style={{ display: 'flex', gap: '10px' }}>
          <Link 
            to={`/projects/${id}/call`}
            className="btn btn-success"
            style={{ padding: '5px 15px', fontSize: '14px' }}
          >
            📞 Video Call
          </Link>
        </div>
      </div>
      <div style={{ flex: 1, overflow: 'hidden' }}>
        <Chat client={chatClient}>
          <Channel channel={channel}>
            <Window>
              <ChannelHeader />
              <MessageList />
              <MessageInput />
            </Window>
            <Thread />
          </Channel>
        </Chat>
      </div>
    </div>
  )
}

export default ChatPage
