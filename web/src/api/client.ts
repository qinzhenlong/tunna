import axios from 'axios'

const api = axios.create({
  baseURL: '/api/v1',
  headers: {
    'Content-Type': 'application/json',
  },
})

// Add token to requests
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// Handle 401 errors (unauthorized)
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token')
      localStorage.removeItem('username')
      window.location.href = '/login'
    }
    return Promise.reject(error)
  }
)

export interface AgentConfig {
  id?: number
  request_timeout: number
  max_body_size_mb: number
}

// ClientConfig 接口已移除 - Client 配置现在是项目特定的，请使用 ProjectClientConfig
// 服务级别配置（如监听地址、最大并发请求数等）通过全局配置管理

export interface GlobalConfig {
  id?: number
  cleanup_success_hours: number
  log_level: string
  client_listen_address: string
  client_max_concurrent_requests: number
  client_poll_interval_ms: number
  agent_batch_size: number
  agent_poll_interval_ms: number
  agent_config_check_interval_ms: number
  config_encryption_key?: string
}

export const configApi = {
  // Agent and Client configs are now project-specific - see projectsApi
  // Database config is now managed via environment variables
  getGlobalConfig: () => api.get<GlobalConfig>('/config/global'),
  updateGlobalConfig: (config: GlobalConfig) =>
    api.put('/config/global', config),
}

export interface RequestRecord {
  id: string
  target_hint: string
  project: string
  method: string
  path: string
  encrypted: boolean
  status: string
  agent_id?: string
  created_at: string
}

export interface RequestDetail extends RequestRecord {
  headers: Record<string, string>
  body: string
  body_size: number
  response?: {
    status_code: number
    headers: Record<string, string>
    body: string
    body_size: number
    error_message?: string
    created_at: string
  }
}

export interface RequestStats {
  pending: number
  processing: number
  completed: number
  failed: number
  total: number
}

export interface RequestsResponse {
  requests: RequestRecord[]
  pagination: {
    page: number
    page_size: number
    total: number
    total_pages: number
  }
}

export interface Project {
  id: number
  name: string
  description: string
  enabled: boolean
  created_at: string
  updated_at: string
}

export interface ProjectAgentConfig {
  id?: number
  project_id: number
  allowed_targets: string
  request_timeout: number
  max_body_size_mb: number
}

export interface ProjectClientConfig {
  id?: number
  project_id: number
  response_timeout: number
}

export const requestsApi = {
  getRequests: (page?: number, pageSize?: number, status?: string, project?: string) => {
    const params = new URLSearchParams()
    if (page) params.append('page', page.toString())
    if (pageSize) params.append('page_size', pageSize.toString())
    if (status) params.append('status', status)
    if (project) params.append('project', project)
    return api.get<RequestsResponse>(`/requests?${params.toString()}`)
  },
  getRequestDetail: (id: string) =>
    api.get<RequestDetail>(`/requests/${id}`),
  getRequestStats: () => api.get<RequestStats>('/requests/stats'),
}

export const projectsApi = {
  listProjects: (search?: string) => {
    const params = search ? { search } : {}
    return api.get<{ projects: Project[] }>('/projects', { params })
  },
  getProject: (id: number) => api.get<Project>(`/projects/${id}`),
  createProject: (project: Omit<Project, 'id' | 'created_at' | 'updated_at'>) =>
    api.post<Project>('/projects', project),
  updateProject: (id: number, project: Omit<Project, 'id' | 'created_at' | 'updated_at'>) =>
    api.put<Project>(`/projects/${id}`, project),
  deleteProject: (id: number) => api.delete(`/projects/${id}`),
  getProjectAgentConfig: (projectId: number) =>
    api.get<ProjectAgentConfig>(`/projects/${projectId}/config/agent`),
  updateProjectAgentConfig: (projectId: number, config: ProjectAgentConfig) =>
    api.put(`/projects/${projectId}/config/agent`, config),
  getProjectClientConfig: (projectId: number) =>
    api.get<ProjectClientConfig>(`/projects/${projectId}/config/client`),
  updateProjectClientConfig: (projectId: number, config: ProjectClientConfig) =>
    api.put(`/projects/${projectId}/config/client`, config),
}

