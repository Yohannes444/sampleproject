import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { projectsAPI } from '../api/projects'

function CreateProject() {
  const navigate = useNavigate()
  const [formData, setFormData] = useState({
    title: '',
    description: '',
    type: 'remote',
    budget: '',
    currency: 'USD',
    deadline: '',
    skills: '',
    category: '',
    location: '',
  })
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const handleChange = (e) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value,
    })
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    setError('')
    setLoading(true)

    try {
      const projectData = {
        title: formData.title,
        description: formData.description,
        type: formData.type,
      }

      if (formData.budget) {
        projectData.budget = parseFloat(formData.budget)
        projectData.currency = formData.currency
      }

      if (formData.deadline) {
        const deadlineDate = new Date(formData.deadline)
        projectData.deadline = deadlineDate.toISOString()
      }

      if (formData.skills) {
        projectData.skills = formData.skills.split(',').map(s => s.trim()).filter(s => s)
      }

      if (formData.category) {
        projectData.category = formData.category
      }

      if (formData.location) {
        projectData.location = formData.location
      }

      const project = await projectsAPI.create(projectData)
      navigate(`/projects/${project.id}`)
    } catch (error) {
      setError(error.response?.data?.error || 'Failed to create project')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="container">
      <h1>Create Project</h1>
      <div className="card">
        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <label>Title *</label>
            <input
              type="text"
              name="title"
              value={formData.title}
              onChange={handleChange}
              required
            />
          </div>
          <div className="form-group">
            <label>Description *</label>
            <textarea
              name="description"
              value={formData.description}
              onChange={handleChange}
              required
            />
          </div>
          <div className="form-group">
            <label>Type *</label>
            <select
              name="type"
              value={formData.type}
              onChange={handleChange}
              required
            >
              <option value="remote">Remote</option>
              <option value="onsite">Onsite</option>
              <option value="hybrid">Hybrid</option>
            </select>
          </div>
          <div className="form-group">
            <label>Budget</label>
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
                name="budget"
                value={formData.budget}
                onChange={handleChange}
                placeholder="Amount"
                style={{ flex: 1 }}
              />
            </div>
          </div>
          <div className="form-group">
            <label>Deadline</label>
            <input
              type="datetime-local"
              name="deadline"
              value={formData.deadline}
              onChange={handleChange}
            />
          </div>
          <div className="form-group">
            <label>Skills (comma-separated)</label>
            <input
              type="text"
              name="skills"
              value={formData.skills}
              onChange={handleChange}
              placeholder="e.g., React, Node.js, Python"
            />
          </div>
          <div className="form-group">
            <label>Category</label>
            <input
              type="text"
              name="category"
              value={formData.category}
              onChange={handleChange}
            />
          </div>
          <div className="form-group">
            <label>Location</label>
            <input
              type="text"
              name="location"
              value={formData.location}
              onChange={handleChange}
            />
          </div>
          {error && <div className="error">{error}</div>}
          <button type="submit" className="btn btn-primary" disabled={loading}>
            {loading ? 'Creating...' : 'Create Project'}
          </button>
        </form>
      </div>
    </div>
  )
}

export default CreateProject
