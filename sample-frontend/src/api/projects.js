import apiClient from './client'

export const projectsAPI = {
  list: async (params = {}) => {
    const response = await apiClient.get('/projects', { params })
    return response.data
  },

  listMy: async (params = {}) => {
    const response = await apiClient.get('/projects/my', { params })
    return response.data
  },

  get: async (id) => {
    const response = await apiClient.get(`/projects/${id}`)
    return response.data
  },

  create: async (projectData) => {
    const response = await apiClient.post('/projects', projectData)
    return response.data
  },

  update: async (id, projectData) => {
    const response = await apiClient.put(`/projects/${id}`, projectData)
    return response.data
  },

  delete: async (id) => {
    const response = await apiClient.delete(`/projects/${id}`)
    return response.data
  },
}
