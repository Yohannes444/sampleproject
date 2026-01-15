import apiClient from './client'

export const proposalsAPI = {
  create: async (proposalData) => {
    const response = await apiClient.post('/proposals', proposalData)
    return response.data
  },

  get: async (id) => {
    const response = await apiClient.get(`/proposals/${id}`)
    return response.data
  },

  listByProject: async (projectId) => {
    const response = await apiClient.get(`/projects/${projectId}/proposals`)
    return response.data
  },

  listMy: async (params = {}) => {
    const response = await apiClient.get('/proposals/my', { params })
    return response.data
  },

  updateStatus: async (id, status) => {
    const response = await apiClient.put(`/proposals/${id}/status`, { status })
    return response.data
  },
}
