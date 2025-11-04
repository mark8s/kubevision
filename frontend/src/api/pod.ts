import request from './index'

export function listPods(params?: any) {
  return request({
    url: '/pods',
    method: 'get',
    params
  })
}

export function getPod(namespace: string, name: string) {
  return request({
    url: `/pods/${namespace}/${name}`,
    method: 'get'
  })
}

export function getPodDetail(namespace: string, name: string) {
  return request({
    url: `/pods/${namespace}/${name}/detail`,
    method: 'get'
  })
}

export function getPodEvents(namespace: string, name: string) {
  return request({
    url: `/pods/${namespace}/${name}/events`,
    method: 'get'
  })
}

export function getPodLogs(namespace: string, name: string, container?: string) {
  return request({
    url: `/pods/${namespace}/${name}/logs`,
    method: 'get',
    params: { container }
  })
}

export function deletePod(namespace: string, name: string) {
  return request({
    url: `/pods/${namespace}/${name}`,
    method: 'delete'
  })
}

