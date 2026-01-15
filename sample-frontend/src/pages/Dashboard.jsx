import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { useAuth } from '../contexts/AuthContext'
import { projectsAPI } from '../api/projects'
import { proposalsAPI } from '../api/proposals'

function Dashboard() {
  const { user } = useAuth()
  const [projects, setProjects] = useState([])
  const [acceptedProjects, setAcceptedProjects] = useState([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    loadProjects()
  }, [])

  const loadProjects = async () => {
    try {
      if (user?.role === 'client') {
        // Clients see their own projects
        const data = await projectsAPI.listMy()
        setProjects(data)
      } else {
        // Freelancers see open projects (available to apply)
        const openProjects = await projectsAPI.list({ status: 'open' })
        // Filter out projects that already have a freelancer assigned
        setProjects(openProjects.filter(p => !p.freelancer_id))
        
        // Load projects where freelancer's proposals were accepted
        const myProposals = await proposalsAPI.listMy({ type: 'sent' })
        const acceptedProposalIds = myProposals
          .filter(p => p.status === 'accepted')
          .map(p => p.project_id)
        
        if (acceptedProposalIds.length > 0) {
          const acceptedProjectsData = await Promise.all(
            acceptedProposalIds.map(id => projectsAPI.get(id).catch(() => null))
          )
          setAcceptedProjects(acceptedProjectsData.filter(p => p !== null))
        }
      }
    } catch (error) {
      console.error('Failed to load projects:', error)
    } finally {
      setLoading(false)
    }
  }

  if (loading) {
    return <div className="container"><div className="loading">Loading...</div></div>
  }

  return (
    <div className="container">
      <h1>Welcome, {user?.first_name}!</h1>
      <p>Role: {user?.role}</p>
      
      {/* Show accepted projects for freelancers */}
      {user?.role === 'freelancer' && acceptedProjects.length > 0 && (
        <div style={{ marginTop: '30px' }}>
          <h2>My Accepted Projects</h2>
          <div>
            {acceptedProjects.map((project) => (
              <div key={project.id} className="card" style={{ background: '#d4edda' }}>
                <h3>
                  <Link to={`/projects/${project.id}`}>{project.title}</Link>
                </h3>
                <p>{project.description}</p>
                <div style={{ marginTop: '10px', display: 'flex', gap: '10px', flexWrap: 'wrap' }}>
                  <span style={{ 
                    padding: '5px 10px', 
                    background: '#28a745', 
                    color: 'white',
                    borderRadius: '5px',
                    fontSize: '14px'
                  }}>
                    Accepted
                  </span>
                  <span style={{ 
                    padding: '5px 10px', 
                    background: '#e9ecef', 
                    borderRadius: '5px',
                    fontSize: '14px'
                  }}>
                    {project.status}
                  </span>
                </div>
                {project.get_stream_channel_id && (
                  <div style={{ marginTop: '10px' }}>
                    <Link 
                      to={`/projects/${project.id}/chat`} 
                      className="btn btn-primary"
                      style={{ marginRight: '10px' }}
                    >
                      Open Chat
                    </Link>
                    <Link 
                      to={`/projects/${project.id}/call`} 
                      className="btn btn-success"
                    >
                      Start Call
                    </Link>
                  </div>
                )}
              </div>
            ))}
          </div>
        </div>
      )}
      
      <div style={{ marginTop: '30px' }}>
        <h2>{user?.role === 'client' ? 'My Projects' : 'Available Projects'}</h2>
        {projects.length === 0 ? (
          <div className="card">
            <p>{user?.role === 'client' ? 'No projects yet.' : 'No available projects at the moment.'}</p>
            {user?.role === 'client' && (
              <Link to="/projects/create" className="btn btn-primary">
                Create Your First Project
              </Link>
            )}
          </div>
        ) : (
          <div>
            {projects.map((project) => (
              <div key={project.id} className="card">
                <h3>
                  <Link to={`/projects/${project.id}`}>{project.title}</Link>
                </h3>
                <p>{project.description}</p>
                <div style={{ marginTop: '10px', display: 'flex', gap: '10px', flexWrap: 'wrap' }}>
                  <span style={{ 
                    padding: '5px 10px', 
                    background: '#e9ecef', 
                    borderRadius: '5px',
                    fontSize: '14px'
                  }}>
                    {project.status}
                  </span>
                  <span style={{ 
                    padding: '5px 10px', 
                    background: '#e9ecef', 
                    borderRadius: '5px',
                    fontSize: '14px'
                  }}>
                    {project.type}
                  </span>
                  {project.budget && (
                    <span style={{ 
                      padding: '5px 10px', 
                      background: '#e9ecef', 
                      borderRadius: '5px',
                      fontSize: '14px'
                    }}>
                      {project.currency || '$'}{project.budget}
                    </span>
                  )}
                </div>
                {user?.role === 'client' && project.freelancer_id && project.get_stream_channel_id && (
                  <div style={{ marginTop: '10px' }}>
                    <Link 
                      to={`/projects/${project.id}/chat`} 
                      className="btn btn-primary"
                      style={{ marginRight: '10px' }}
                    >
                      Open Chat
                    </Link>
                    <Link 
                      to={`/projects/${project.id}/call`} 
                      className="btn btn-success"
                    >
                      Start Call
                    </Link>
                  </div>
                )}
                {user?.role === 'freelancer' && !project.freelancer_id && (
                  <div style={{ marginTop: '10px' }}>
                    <Link 
                      to={`/projects/${project.id}/apply`} 
                      className="btn btn-primary"
                    >
                      Apply for Project
                    </Link>
                  </div>
                )}
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}

export default Dashboard
