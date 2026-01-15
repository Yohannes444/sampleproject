import apiClient from './client'

export const chatAPI = {
  createChannel: async (projectId) => {
    const response = await apiClient.post('/chat/channels', {
      project_id: projectId,
    })
    return response.data
  },

  getChannelToken: async (channelId) => {
    const response = await apiClient.get(`/chat/channels/${channelId}/token`)
    return response.data
  },

  getMessages: async (channelId, limit = 50) => {
    const response = await apiClient.get(`/chat/channels/${channelId}/messages`, {
      params: { limit },
    })
    return response.data
  },

  sendMessage: async (channelId, message) => {
    const response = await apiClient.post('/chat/messages', {
      channel_id: channelId,
      message,
    })
    return response.data
  },
}
