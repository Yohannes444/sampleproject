import { useEffect, useState } from 'react'
import { useParams, useNavigate, Link } from 'react-router-dom'
import { StreamVideo, StreamVideoClient, Call, CallControls, SpeakerLayout } from '@stream-io/video-react-sdk'
import { callsAPI } from '../api/calls'
import { useAuth } from '../contexts/AuthContext'
import '@stream-io/video-react-sdk/dist/css/styles.css'

function CallPage() {
  const { id } = useParams()
  const navigate = useNavigate()
  const { user } = useAuth()
  const [videoClient, setVideoClient] = useState(null)
  const [call, setCall] = useState(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [callType, setCallType] = useState('video')

  useEffect(() => {
    return () => {
      if (call) {
        call.leave()
      }
      if (videoClient) {
        videoClient.disconnectUser()
      }
    }
  }, [])

  const createCall = async (type) => {
    try {
      setLoading(true)
      setError('')
      
      // Create call via backend
      const callData = await callsAPI.create(id, type)
      const callId = callData.id || callData.call_id
      
      if (!callId) {
        throw new Error('Failed to get call ID')
      }

      // Get call token
      const tokenData = await callsAPI.getToken(callId)

      // Get API key and user ID from chat token (they use the same GetStream account)
      // This is a workaround since video handler doesn't return api_key
      let apiKey, userId
      try {
        const { projectsAPI } = await import('../api/projects')
        const project = await projectsAPI.get(id)
        if (project.get_stream_channel_id) {
          const { chatAPI } = await import('../api/chat')
          const chatTokenData = await chatAPI.getChannelToken(project.get_stream_channel_id)
          apiKey = chatTokenData.api_key
          userId = chatTokenData.user_id
        }
      } catch (e) {
        console.warn('Could not get API key from chat, using defaults', e)
      }

      if (!apiKey) {
        // Fallback: try to get from environment or use a default
        // In production, the backend should return api_key in the call token response
        throw new Error('API key not available. Please ensure GetStream is configured.')
      }

      // Initialize Stream Video client
      const client = new StreamVideoClient({
        apiKey: apiKey,
        user: {
          id: userId || user.id,
          name: `${user.first_name} ${user.last_name}`,
        },
        token: tokenData.token,
      })

      setVideoClient(client)

      // Create call instance - use 'default' as call type for GetStream Video
      const callInstance = client.call('default', callId)
      await callInstance.join({ create: true })
      setCall(callInstance)
    } catch (error) {
      console.error('Failed to create call:', error)
      setError(error.response?.data?.error || error.message || 'Failed to create call')
    } finally {
      setLoading(false)
    }
  }

  const handleEndCall = async () => {
    if (call) {
      try {
        const callId = call.id || call.cid?.split(':')[1]
        if (callId) {
          await callsAPI.end(callId)
        }
        call.leave()
      } catch (error) {
        console.error('Failed to end call:', error)
      }
    }
    navigate(`/projects/${id}`)
  }

  if (loading && !call) {
    return (
      <div className="container">
        <div className="card">
          <h2>Start a Call</h2>
          <div style={{ marginBottom: '20px' }}>
            <label>
              <input
                type="radio"
                value="video"
                checked={callType === 'video'}
                onChange={(e) => setCallType(e.target.value)}
                style={{ marginRight: '10px' }}
              />
              Video Call
            </label>
            <label style={{ marginLeft: '20px' }}>
              <input
                type="radio"
                value="audio"
                checked={callType === 'audio'}
                onChange={(e) => setCallType(e.target.value)}
                style={{ marginRight: '10px' }}
              />
              Audio Call
            </label>
          </div>
          <button
            onClick={() => createCall(callType)}
            className="btn btn-primary"
            disabled={loading}
          >
            {loading ? 'Creating call...' : `Start ${callType === 'video' ? 'Video' : 'Audio'} Call`}
          </button>
          {error && <div className="error" style={{ marginTop: '10px' }}>{error}</div>}
          <Link to={`/projects/${id}`} className="btn btn-secondary" style={{ marginTop: '20px', display: 'block' }}>
            Back to Project
          </Link>
        </div>
      </div>
    )
  }

  if (error && !call) {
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

  if (!videoClient || !call) {
    return (
      <div className="container">
        <div className="card">
          <div className="error">Call not available</div>
          <Link to={`/projects/${id}`} className="btn btn-secondary" style={{ marginTop: '20px' }}>
            Back to Project
          </Link>
        </div>
      </div>
    )
  }

  return (
    <div style={{ height: 'calc(100vh - 80px)', display: 'flex', flexDirection: 'column' }}>
      <div style={{ padding: '10px 20px', background: '#2c3e50', color: 'white' }}>
        <Link to={`/projects/${id}`} style={{ color: 'white', textDecoration: 'none' }}>
          ← Back to Project
        </Link>
      </div>
      <div style={{ flex: 1, overflow: 'hidden' }}>
        <StreamVideo client={videoClient}>
          <Call call={call}>
            <SpeakerLayout />
            <CallControls onLeave={handleEndCall} />
          </Call>
        </StreamVideo>
      </div>
    </div>
  )
}

export default CallPage
