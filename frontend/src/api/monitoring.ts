import api from './index'

// Metrics
export const getNodeMetrics = () => api.get('/monitoring/metrics/nodes')
export const getPodMetrics = (namespace?: string) => 
  api.get('/monitoring/metrics/pods', { params: { namespace } })

// 告警规则
export const listAlerts = () => api.get('/monitoring/alerts')
export const getAlert = (id: string) => api.get(`/monitoring/alerts/${id}`)
export const createAlert = (data: any) => api.post('/monitoring/alerts', data)
export const updateAlert = (id: string, data: any) => api.put(`/monitoring/alerts/${id}`, data)
export const deleteAlert = (id: string) => api.delete(`/monitoring/alerts/${id}`)

// 告警历史
export const getAlertHistory = (params?: any) => api.get('/monitoring/alert-history', { params })

