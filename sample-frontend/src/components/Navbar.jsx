import { Link, useNavigate } from 'react-router-dom'
import { useAuth } from '../contexts/AuthContext'
import './Navbar.css'

function Navbar() {
  const { user, logout } = useAuth()
  const navigate = useNavigate()

  const handleLogout = () => {
    logout()
    navigate('/login')
  }

  if (!user) {
    return null
  }

  return (
    <nav className="navbar">
      <div className="container">
        <div className="navbar-content">
          <Link to="/" className="navbar-brand">
            Freelance Platform
          </Link>
          <div className="navbar-menu">
            <Link to="/" className="navbar-link">Dashboard</Link>
            <Link to="/projects" className="navbar-link">Projects</Link>
            {user.role === 'client' && (
              <Link to="/projects/create" className="navbar-link">Create Project</Link>
            )}
            <div className="navbar-user">
              <span>{user.first_name} {user.last_name} ({user.role})</span>
              <button onClick={handleLogout} className="btn btn-secondary">
                Logout
              </button>
            </div>
          </div>
        </div>
      </div>
    </nav>
  )
}

export default Navbar
