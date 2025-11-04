import api from './index'

export const getDashboardOverview = () => api.get('/dashboard/overview')
export const getResourceUsage = () => api.get('/dashboard/resource-usage')
export const getPodStatus = (namespace?: string) => 
  api.get('/dashboard/pod-status', { params: { namespace } })
export const getNamespaceResources = () => api.get('/dashboard/namespace-resources')

