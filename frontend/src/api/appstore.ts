import api from './index'

// Helm 仓库
export const listHelmRepos = () => api.get('/appstore/repos')
export const addHelmRepo = (data: any) => api.post('/appstore/repos', data)
export const deleteHelmRepo = (name: string) => api.delete(`/appstore/repos/${name}`)
export const updateHelmRepos = () => api.post('/appstore/repos/update')

// Charts
export const listCharts = (params?: any) => api.get('/appstore/charts', { params })
export const getChartDetail = (repo: string, name: string) => 
  api.get(`/appstore/charts/${repo}/${name}`)
export const getChartVersions = (repo: string, name: string) => 
  api.get(`/appstore/charts/${repo}/${name}/versions`)

// Releases
export const listReleases = (namespace?: string) => 
  api.get('/appstore/releases', { params: { namespace } })
export const getRelease = (namespace: string, name: string) => 
  api.get(`/appstore/releases/${namespace}/${name}`)
export const installRelease = (data: any) => api.post('/appstore/releases', data)
export const upgradeRelease = (namespace: string, name: string, data: any) => 
  api.put(`/appstore/releases/${namespace}/${name}`, data)
export const uninstallRelease = (namespace: string, name: string) => 
  api.delete(`/appstore/releases/${namespace}/${name}`)
export const rollbackRelease = (namespace: string, name: string, data: any) => 
  api.post(`/appstore/releases/${namespace}/${name}/rollback`, data)

