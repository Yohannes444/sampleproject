import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { projectsAPI } from '../api/projects'

function Projects() {
  const [projects, setProjects] = useState([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    loadProjects()
  }, [])

  const loadProjects = async () => {
    try {
      const data = await projectsAPI.list()
      setProjects(data)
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
      <h1>All Projects</h1>
      {projects.length === 0 ? (
        <div className="card">
          <p>No projects available.</p>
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
            </div>
          ))}
        </div>
      )}
    </div>
  )
}

export default Projects
