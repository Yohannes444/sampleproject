import apiClient from './client'

export const callsAPI = {
  create: async (projectId, type) => {
    const response = await apiClient.post('/calls', {
      project_id: projectId,
      type,
    })
    return response.data
  },

  get: async (callId) => {
    const response = await apiClient.get(`/calls/${callId}`)
    return response.data
  },

  getToken: async (callId) => {
    const response = await apiClient.get(`/calls/${callId}/token`)
    return response.data
  },

  end: async (callId) => {
    const response = await apiClient.post(`/calls/${callId}/end`)
    return response.data
  },
}
