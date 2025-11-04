import api from './index'

// 集群信息
export const getClusterInfo = () => api.get('/cluster/info')
export const getClusterVersion = () => api.get('/cluster/version')

// 命名空间
export const listNamespaces = () => api.get('/namespaces')
export const getNamespace = (name: string) => api.get(`/namespaces/${name}`)
export const createNamespace = (data: any) => api.post('/namespaces', data)
export const deleteNamespace = (name: string) => api.delete(`/namespaces/${name}`)

// Pods
export const listPods = (namespace?: string, labelSelector?: string) => 
  api.get('/pods', { params: { namespace, labelSelector } })
export const getPod = (namespace: string, name: string) => api.get(`/pods/${namespace}/${name}`)
export const deletePod = (namespace: string, name: string) => api.delete(`/pods/${namespace}/${name}`)
export const getPodLogs = (namespace: string, name: string, container?: string) => 
  api.get(`/pods/${namespace}/${name}/logs`, { params: { container } })

// Deployments
export const listDeployments = (namespace?: string) => api.get('/deployments', { params: { namespace } })
export const getDeployment = (namespace: string, name: string) => api.get(`/deployments/${namespace}/${name}`)
export const createDeployment = (data: any) => api.post('/deployments', data)
export const updateDeployment = (namespace: string, name: string, data: any) => 
  api.put(`/deployments/${namespace}/${name}`, data)
export const deleteDeployment = (namespace: string, name: string) => api.delete(`/deployments/${namespace}/${name}`)
export const scaleDeployment = (namespace: string, name: string, replicas: number) => 
  api.put(`/deployments/${namespace}/${name}/scale`, { replicas })
export const restartDeployment = (namespace: string, name: string) => 
  api.post(`/deployments/${namespace}/${name}/restart`)

// Services
export const listServices = (namespace?: string) => api.get('/services', { params: { namespace } })
export const getService = (namespace: string, name: string) => api.get(`/services/${namespace}/${name}`)
export const createService = (data: any) => api.post('/services', data)
export const updateService = (namespace: string, name: string, data: any) => 
  api.put(`/services/${namespace}/${name}`, data)
export const deleteService = (namespace: string, name: string) => api.delete(`/services/${namespace}/${name}`)

// ConfigMaps
export const listConfigMaps = (namespace?: string) => api.get('/configmaps', { params: { namespace } })
export const getConfigMap = (namespace: string, name: string) => api.get(`/configmaps/${namespace}/${name}`)
export const createConfigMap = (data: any) => api.post('/configmaps', data)
export const updateConfigMap = (namespace: string, name: string, data: any) => 
  api.put(`/configmaps/${namespace}/${name}`, data)
export const deleteConfigMap = (namespace: string, name: string) => api.delete(`/configmaps/${namespace}/${name}`)

// Secrets
export const listSecrets = (namespace?: string) => api.get('/secrets', { params: { namespace } })
export const getSecret = (namespace: string, name: string) => api.get(`/secrets/${namespace}/${name}`)
export const createSecret = (data: any) => api.post('/secrets', data)
export const updateSecret = (namespace: string, name: string, data: any) => 
  api.put(`/secrets/${namespace}/${name}`, data)
export const deleteSecret = (namespace: string, name: string) => api.delete(`/secrets/${namespace}/${name}`)

// Nodes
export const listNodes = () => api.get('/nodes')
export const getNode = (name: string) => api.get(`/nodes/${name}`)

// StatefulSets
export const listStatefulSets = (namespace?: string) => api.get('/statefulsets', { params: { namespace } })
export const getStatefulSet = (namespace: string, name: string) => api.get(`/statefulsets/${namespace}/${name}`)
export const createStatefulSet = (data: any) => api.post('/statefulsets', data)
export const updateStatefulSet = (namespace: string, name: string, data: any) => 
  api.put(`/statefulsets/${namespace}/${name}`, data)
export const deleteStatefulSet = (namespace: string, name: string) => 
  api.delete(`/statefulsets/${namespace}/${name}`)

// DaemonSets
export const listDaemonSets = (namespace?: string) => api.get('/daemonsets', { params: { namespace } })
export const getDaemonSet = (namespace: string, name: string) => api.get(`/daemonsets/${namespace}/${name}`)

