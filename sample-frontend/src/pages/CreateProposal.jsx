import { useState, useEffect } from 'react'
import { useParams, useNavigate, Link } from 'react-router-dom'
import { useAuth } from '../contexts/AuthContext'
import { projectsAPI } from '../api/projects'
import { proposalsAPI } from '../api/proposals'

function CreateProposal() {
  const { id } = useParams()
  const navigate = useNavigate()
  const { user } = useAuth()
  const [project, setProject] = useState(null)
  const [formData, setFormData] = useState({
    message: '',
    proposedPrice: '',
    currency: 'USD',
    estimatedDays: '',
  })
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    loadProject()
  }, [id])

  const loadProject = async () => {
    try {
      const data = await projectsAPI.get(id)
      setProject(data)
      
      // Check if project already has a freelancer
      if (data.freelancer_id) {
        setError('This project has already been assigned to a freelancer.')
      }
    } catch (error) {
      setError('Failed to load project')
    } finally {
      setLoading(false)
    }
  }

  const handleChange = (e) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value,
    })
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    setError('')
    setSubmitting(true)

    try {
      const proposalData = {
        project_id: id,
        receiver_id: project.client_id, // Client receives the proposal
        message: formData.message,
      }

      if (formData.proposedPrice) {
        proposalData.proposed_price = parseFloat(formData.proposedPrice)
        proposalData.currency = formData.currency
      }

      if (formData.estimatedDays) {
        proposalData.estimated_days = parseInt(formData.estimatedDays)
      }

      await proposalsAPI.create(proposalData)
      // Show success message
      alert('Proposal submitted successfully! The client will review your application.')
      navigate(`/projects/${id}`)
    } catch (error) {
      setError(error.response?.data?.error || 'Failed to submit proposal')
    } finally {
      setSubmitting(false)
    }
  }

  if (loading) {
    return <div className="container"><div className="loading">Loading...</div></div>
  }

  if (!project) {
    return <div className="container"><div className="error">Project not found</div></div>
  }

  if (project.freelancer_id) {
    return (
      <div className="container">
        <div className="card">
          <div className="error">This project has already been assigned to a freelancer.</div>
          <Link to={`/projects/${id}`} className="btn btn-secondary" style={{ marginTop: '20px' }}>
            Back to Project
          </Link>
        </div>
      </div>
    )
  }

  return (
    <div className="container">
      <div style={{ marginBottom: '20px' }}>
        <Link to={`/projects/${id}`} className="btn btn-secondary">← Back to Project</Link>
      </div>

      <div className="card">
        <h1>Apply for Project</h1>
        <h2 style={{ marginTop: '10px', color: '#666' }}>{project.title}</h2>
        <p style={{ marginTop: '10px', color: '#666' }}>{project.description}</p>

        <form onSubmit={handleSubmit} style={{ marginTop: '30px' }}>
          <div className="form-group">
            <label>Your Proposal Message *</label>
            <textarea
              name="message"
              value={formData.message}
              onChange={handleChange}
              required
              placeholder="Explain why you're the right fit for this project..."
              rows={6}
            />
          </div>

          <div className="form-group">
            <label>Proposed Price (Optional)</label>
            <div style={{ display: 'flex', gap: '10px' }}>
              <select
                name="currency"
                value={formData.currency}
                onChange={handleChange}
                style={{ width: '100px' }}
              >
                <option value="USD">USD</option>
                <option value="EUR">EUR</option>
                <option value="GBP">GBP</option>
              </select>
              <input
                type="number"
                name="proposedPrice"
                value={formData.proposedPrice}
                onChange={handleChange}
                placeholder="Amount"
                style={{ flex: 1 }}
                step="0.01"
              />
            </div>
            {project.budget && (
              <small style={{ color: '#666', marginTop: '5px', display: 'block' }}>
                Client's budget: {project.currency || '$'}{project.budget}
              </small>
            )}
          </div>

          <div className="form-group">
            <label>Estimated Days to Complete (Optional)</label>
            <input
              type="number"
              name="estimatedDays"
              value={formData.estimatedDays}
              onChange={handleChange}
              placeholder="e.g., 14"
              min="1"
            />
          </div>

          {error && <div className="error">{error}</div>}
          <button type="submit" className="btn btn-primary" disabled={submitting}>
            {submitting ? 'Submitting...' : 'Submit Proposal'}
          </button>
        </form>
      </div>
    </div>
  )
}

export default CreateProposal
