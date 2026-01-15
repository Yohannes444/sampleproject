import { useEffect, useState } from 'react'
import { useParams, useNavigate, Link } from 'react-router-dom'
import { useAuth } from '../contexts/AuthContext'
import { projectsAPI } from '../api/projects'
import { proposalsAPI } from '../api/proposals'
import { chatAPI } from '../api/chat'

function ProjectDetail() {
  const { id } = useParams()
  const navigate = useNavigate()
  const { user } = useAuth()
  const [project, setProject] = useState(null)
  const [proposals, setProposals] = useState([])
  const [loading, setLoading] = useState(true)
  const [loadingProposals, setLoadingProposals] = useState(false)
  const [error, setError] = useState('')
  const [creatingChannel, setCreatingChannel] = useState(false)

  useEffect(() => {
    loadProject()
    if (user?.role === 'client') {
      loadProposals()
    }
  }, [id, user?.role])

  const loadProject = async () => {
    try {
      const data = await projectsAPI.get(id)
      setProject(data)
    } catch (error) {
      setError('Failed to load project')
    } finally {
      setLoading(false)
    }
  }

  const loadProposals = async () => {
    setLoadingProposals(true)
    try {
      const data = await proposalsAPI.listByProject(id)
      setProposals(data)
    } catch (error) {
      console.error('Failed to load proposals:', error)
    } finally {
      setLoadingProposals(false)
    }
  }

  const handleAcceptProposal = async (proposalId) => {
    if (!window.confirm('Are you sure you want to accept this proposal? This will assign the freelancer to the project and create a chat channel.')) {
      return
    }
    try {
      setError('')
      // Accept the proposal
      await proposalsAPI.updateStatus(proposalId, 'accepted')
      await loadProject() // Reload project to get updated freelancer_id
      await loadProposals() // Reload proposals to update status
      
      // Auto-create chat channel
      try {
        await chatAPI.createChannel(id)
        await loadProject() // Reload to get updated channel ID
        // Redirect to chat
        navigate(`/projects/${id}/chat`)
      } catch (channelError) {
        console.error('Failed to create channel:', channelError)
        // Still show success even if channel creation fails
        alert('Proposal accepted! However, chat channel creation failed. Please try creating it manually.')
      }
    } catch (error) {
      setError(error.response?.data?.error || 'Failed to accept proposal')
    }
  }

  const handleRejectProposal = async (proposalId) => {
    try {
      await proposalsAPI.updateStatus(proposalId, 'rejected')
      await loadProposals()
    } catch (error) {
      setError(error.response?.data?.error || 'Failed to reject proposal')
    }
  }

  const handleCreateChannel = async () => {
    setCreatingChannel(true)
    setError('')
    try {
      const data = await chatAPI.createChannel(id)
      await loadProject() // Reload to get updated channel ID
    } catch (error) {
      setError(error.response?.data?.error || 'Failed to create channel')
    } finally {
      setCreatingChannel(false)
    }
  }

  if (loading) {
    return <div className="container"><div className="loading">Loading...</div></div>
  }

  if (!project) {
    return <div className="container"><div className="error">Project not found</div></div>
  }

  const isProjectMember = project.client_id === user?.id || 
    (project.freelancer_id && project.freelancer_id === user?.id)

  return (
    <div className="container">
      <div style={{ marginBottom: '20px' }}>
        <Link to="/projects" className="btn btn-secondary">← Back to Projects</Link>
      </div>
      
      <div className="card">
        <h1>{project.title}</h1>
        <p style={{ marginTop: '10px', color: '#666' }}>{project.description}</p>
        
        <div style={{ marginTop: '20px', display: 'flex', gap: '10px', flexWrap: 'wrap' }}>
          <span style={{ 
            padding: '5px 10px', 
            background: '#e9ecef', 
            borderRadius: '5px',
            fontSize: '14px'
          }}>
            Status: {project.status}
          </span>
          <span style={{ 
            padding: '5px 10px', 
            background: '#e9ecef', 
            borderRadius: '5px',
            fontSize: '14px'
          }}>
            Type: {project.type}
          </span>
          {project.budget && (
            <span style={{ 
              padding: '5px 10px', 
              background: '#e9ecef', 
              borderRadius: '5px',
              fontSize: '14px'
            }}>
              Budget: {project.currency || '$'}{project.budget}
            </span>
          )}
        </div>

        {project.skills && project.skills.length > 0 && (
          <div style={{ marginTop: '15px' }}>
            <strong>Skills: </strong>
            {project.skills.map((skill, idx) => (
              <span key={idx} style={{ 
                padding: '3px 8px', 
                background: '#d1ecf1', 
                borderRadius: '3px',
                marginRight: '5px',
                fontSize: '13px'
              }}>
                {skill}
              </span>
            ))}
          </div>
        )}

        {/* Show apply button for freelancers if project is open and not assigned */}
        {user?.role === 'freelancer' && !project.freelancer_id && project.status === 'open' && (
          <div style={{ marginTop: '30px', paddingTop: '20px', borderTop: '1px solid #eee' }}>
            <Link 
              to={`/projects/${id}/apply`} 
              className="btn btn-primary"
            >
              Apply for This Project
            </Link>
          </div>
        )}

        {/* Show proposals for clients */}
        {user?.role === 'client' && project.client_id === user?.id && (
          <div style={{ marginTop: '30px', paddingTop: '20px', borderTop: '1px solid #eee' }}>
            <h3>Proposals ({proposals.length})</h3>
            {loadingProposals ? (
              <div className="loading">Loading proposals...</div>
            ) : proposals.length === 0 ? (
              <p style={{ color: '#666', marginTop: '10px' }}>No proposals yet.</p>
            ) : (
              <div style={{ marginTop: '15px' }}>
                {proposals.map((proposal) => (
                  <div key={proposal.id} className="card" style={{ marginBottom: '15px', background: proposal.status === 'accepted' ? '#d4edda' : '#fff' }}>
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'start' }}>
                      <div style={{ flex: 1 }}>
                        <p><strong>Message:</strong> {proposal.message}</p>
                        {proposal.proposed_price > 0 && (
                          <p style={{ marginTop: '5px' }}>
                            <strong>Proposed Price:</strong> {proposal.currency || '$'}{proposal.proposed_price}
                          </p>
                        )}
                        {proposal.estimated_days > 0 && (
                          <p style={{ marginTop: '5px' }}>
                            <strong>Estimated Days:</strong> {proposal.estimated_days}
                          </p>
                        )}
                        <p style={{ marginTop: '5px', fontSize: '14px', color: '#666' }}>
                          Status: <strong>{proposal.status}</strong>
                        </p>
                      </div>
                      {proposal.status === 'sent' && (
                        <div style={{ display: 'flex', gap: '10px' }}>
                          <button
                            onClick={() => handleAcceptProposal(proposal.id)}
                            className="btn btn-success"
                          >
                            Accept
                          </button>
                          <button
                            onClick={() => handleRejectProposal(proposal.id)}
                            className="btn btn-danger"
                          >
                            Reject
                          </button>
                        </div>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        )}

        {/* Show chat/call only when freelancer is assigned */}
        {isProjectMember && project.freelancer_id && (
          <div style={{ marginTop: '30px', paddingTop: '20px', borderTop: '1px solid #eee' }}>
            <h3>Project Actions</h3>
            {project.get_stream_channel_id ? (
              <div style={{ display: 'flex', gap: '10px', marginTop: '10px' }}>
                <Link 
                  to={`/projects/${id}/chat`} 
                  className="btn btn-primary"
                >
                  💬 Open Chat
                </Link>
                <Link 
                  to={`/projects/${id}/call`} 
                  className="btn btn-success"
                >
                  📞 Start Call
                </Link>
              </div>
            ) : (
              <div>
                <p style={{ marginBottom: '10px' }}>
                  Create a chat channel to start communicating with your {user?.role === 'client' ? 'freelancer' : 'client'}.
                </p>
                {error && <div className="error">{error}</div>}
                <button 
                  onClick={async () => {
                    await handleCreateChannel()
                    if (project.get_stream_channel_id) {
                      navigate(`/projects/${id}/chat`)
                    }
                  }}
                  className="btn btn-primary"
                  disabled={creatingChannel}
                >
                  {creatingChannel ? 'Creating...' : 'Create Chat Channel'}
                </button>
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  )
}

export default ProjectDetail
