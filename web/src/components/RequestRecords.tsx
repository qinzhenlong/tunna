import React, { useEffect, useState } from 'react'
import {
  Table,
  Card,
  Tag,
  Button,
  Space,
  Select,
  Statistic,
  Row,
  Col,
  Modal,
  Descriptions,
  message,
  Pagination,
  Tabs,
  Typography,
  Divider,
  Input,
} from 'antd'
import {
  ReloadOutlined,
  EyeOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined,
  ClockCircleOutlined,
  SyncOutlined,
} from '@ant-design/icons'
import { requestsApi, RequestRecord, RequestDetail, RequestStats } from '../api/client'
import type { ColumnsType } from 'antd/es/table'

const { Text } = Typography
const { TextArea } = Input

const { Option } = Select

const RequestRecords: React.FC = () => {
  const [requests, setRequests] = useState<RequestRecord[]>([])
  const [loading, setLoading] = useState(false)
  const [stats, setStats] = useState<RequestStats | null>(null)
  const [pagination, setPagination] = useState({
    page: 1,
    pageSize: 20,
    total: 0,
    totalPages: 0,
  })
  const [statusFilter, setStatusFilter] = useState<string>('')
  const [projectFilter, setProjectFilter] = useState<string>('')
  const [availableProjects, setAvailableProjects] = useState<string[]>([])
  const [detailModalVisible, setDetailModalVisible] = useState(false)
  const [selectedRequest, setSelectedRequest] = useState<RequestDetail | null>(null)

  useEffect(() => {
    loadRequests()
    loadStats()
    // 每 5 秒自动刷新
    const interval = setInterval(() => {
      loadRequests()
      loadStats()
    }, 5000)
    return () => clearInterval(interval)
  }, [pagination.page, pagination.pageSize, statusFilter, projectFilter])

  const loadRequests = async () => {
    setLoading(true)
    try {
      const response = await requestsApi.getRequests(
        pagination.page,
        pagination.pageSize,
        statusFilter || undefined,
        projectFilter || undefined
      )
      setRequests(response.data.requests)
      setPagination({
        ...pagination,
        total: response.data.pagination.total,
        totalPages: response.data.pagination.total_pages,
      })
      
      // Extract unique projects from requests
      const projects = new Set<string>()
      response.data.requests.forEach((req: RequestRecord) => {
        if (req.project) {
          projects.add(req.project)
        }
      })
      setAvailableProjects(Array.from(projects).sort())
    } catch (error: any) {
      message.error('加载请求记录失败: ' + (error.message || '未知错误'))
    } finally {
      setLoading(false)
    }
  }

  const loadStats = async () => {
    try {
      const response = await requestsApi.getRequestStats()
      setStats(response.data)
    } catch (error) {
      // 忽略统计加载错误
    }
  }

  const loadRequestDetail = async (id: string) => {
    try {
      const response = await requestsApi.getRequestDetail(id)
      setSelectedRequest(response.data)
      setDetailModalVisible(true)
    } catch (error: any) {
      message.error('加载请求详情失败: ' + (error.message || '未知错误'))
    }
  }

  const getStatusTag = (status: string) => {
    const statusConfig: Record<string, { color: string; icon: React.ReactNode }> = {
      pending: { color: 'default', icon: <ClockCircleOutlined /> },
      processing: { color: 'processing', icon: <SyncOutlined spin /> },
      completed: { color: 'success', icon: <CheckCircleOutlined /> },
      failed: { color: 'error', icon: <CloseCircleOutlined /> },
    }
    const config = statusConfig[status] || { color: 'default', icon: null }
    return (
      <Tag color={config.color} icon={config.icon}>
        {status}
      </Tag>
    )
  }

  const columns: ColumnsType<RequestRecord> = [
    {
      title: '请求 ID',
      dataIndex: 'id',
      key: 'id',
      width: 360,
      render: (text: string) => (
        <Text 
          copyable 
          style={{ fontFamily: 'monospace', fontSize: '12px' }}
        >
          {text}
        </Text>
      ),
    },
    {
      title: '项目',
      dataIndex: 'project',
      key: 'project',
      width: 120,
      render: (project: string) => 
        project ? <Tag className="tech-tag" color="purple">{project}</Tag> : <Tag className="tech-tag">未指定</Tag>,
    },
    {
      title: '目标服务',
      dataIndex: 'target_hint',
      key: 'target_hint',
      width: 200,
    },
    {
      title: '方法',
      dataIndex: 'method',
      key: 'method',
      width: 80,
      render: (method: string) => <Tag className="tech-tag" color="blue">{method}</Tag>,
    },
    {
      title: '路径',
      dataIndex: 'path',
      key: 'path',
      ellipsis: true,
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 120,
      render: (status: string) => getStatusTag(status),
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 180,
      render: (time: string) => new Date(time).toLocaleString('zh-CN'),
    },
    {
      title: '操作',
      key: 'action',
      width: 100,
      render: (_: any, record: RequestRecord) => (
        <Button
          type="link"
          icon={<EyeOutlined />}
          onClick={() => loadRequestDetail(record.id)}
          style={{ color: '#0096ff' }}
        >
          详情
        </Button>
      ),
    },
  ]

  return (
    <div>
      {/* 统计卡片 */}
      {stats && (
        <Row gutter={16} style={{ marginBottom: 24 }}>
          <Col span={6}>
            <Card className="tech-stat-card">
              <Statistic
                title={<span style={{ color: 'rgba(255, 255, 255, 0.8)' }}>总请求数</span>}
                value={stats.total}
                valueStyle={{ color: '#0096ff' }}
                prefix={<ClockCircleOutlined />}
              />
            </Card>
          </Col>
          <Col span={6}>
            <Card className="tech-stat-card">
              <Statistic
                title={<span style={{ color: 'rgba(255, 255, 255, 0.8)' }}>待处理</span>}
                value={stats.pending}
                valueStyle={{ color: '#faad14' }}
                prefix={<ClockCircleOutlined />}
              />
            </Card>
          </Col>
          <Col span={6}>
            <Card className="tech-stat-card">
              <Statistic
                title={<span style={{ color: 'rgba(255, 255, 255, 0.8)' }}>已完成</span>}
                value={stats.completed}
                valueStyle={{ color: '#52c41a' }}
                prefix={<CheckCircleOutlined />}
              />
            </Card>
          </Col>
          <Col span={6}>
            <Card className="tech-stat-card">
              <Statistic
                title={<span style={{ color: 'rgba(255, 255, 255, 0.8)' }}>失败</span>}
                value={stats.failed}
                valueStyle={{ color: '#ff4d4f' }}
                prefix={<CloseCircleOutlined />}
              />
            </Card>
          </Col>
        </Row>
      )}

      {/* 请求记录表格 */}
      <Card
        className="tech-card"
        title={<span className="tech-title">请求记录</span>}
        extra={
          <Space>
            <Select
              className="tech-select"
              style={{ width: 150 }}
              placeholder="筛选项目"
              allowClear
              value={projectFilter || undefined}
              onChange={(value) => {
                setProjectFilter(value || '')
                setPagination({ ...pagination, page: 1 })
              }}
            >
              {availableProjects.map((project) => (
                <Option key={project} value={project}>
                  {project}
                </Option>
              ))}
            </Select>
            <Select
              className="tech-select"
              style={{ width: 150 }}
              placeholder="筛选状态"
              allowClear
              value={statusFilter || undefined}
              onChange={(value) => {
                setStatusFilter(value || '')
                setPagination({ ...pagination, page: 1 })
              }}
            >
              <Option value="pending">待处理</Option>
              <Option value="processing">处理中</Option>
              <Option value="completed">已完成</Option>
              <Option value="failed">失败</Option>
            </Select>
            <Button icon={<ReloadOutlined />} onClick={loadRequests} className="tech-button">
              刷新
            </Button>
          </Space>
        }
      >
        <Table
          className="tech-table tech-scrollbar"
          columns={columns}
          dataSource={requests}
          rowKey="id"
          loading={loading}
          pagination={false}
          scroll={{ x: 1400 }}
        />
        <div style={{ marginTop: 16, textAlign: 'right' }}>
          <Pagination
            className="tech-pagination"
            current={pagination.page}
            pageSize={pagination.pageSize}
            total={pagination.total}
            showSizeChanger
            showQuickJumper
            showTotal={(total) => <span style={{ color: 'rgba(255, 255, 255, 0.8)' }}>共 {total} 条记录</span>}
            onChange={(page, pageSize) => {
              setPagination({ ...pagination, page, pageSize })
            }}
            onShowSizeChange={(_, pageSize) => {
              setPagination({ ...pagination, page: 1, pageSize })
            }}
          />
        </div>
      </Card>

      {/* 详情模态框 */}
      <Modal
        className="tech-modal"
        title={<span className="tech-title">请求详情</span>}
        open={detailModalVisible}
        onCancel={() => setDetailModalVisible(false)}
        footer={null}
        width={1000}
        style={{ top: 20 }}
      >
        {selectedRequest && (
          <Tabs
            className="tech-tabs"
            defaultActiveKey="basic"
            items={[
              {
                key: 'basic',
                label: '基本信息',
                children: (
                  <Descriptions className="tech-descriptions" bordered column={1}>
                    <Descriptions.Item label="请求 ID">
                      <span style={{ fontFamily: 'monospace' }}>{selectedRequest.id}</span>
                    </Descriptions.Item>
                    <Descriptions.Item label="目标服务">
                      {selectedRequest.target_hint}
                    </Descriptions.Item>
                    <Descriptions.Item label="HTTP 方法">
                      <Tag className="tech-tag" color="blue">{selectedRequest.method}</Tag>
                    </Descriptions.Item>
                    <Descriptions.Item label="请求路径">
                      {selectedRequest.path}
                    </Descriptions.Item>
                    <Descriptions.Item label="状态">
                      {getStatusTag(selectedRequest.status)}
                    </Descriptions.Item>
                    {selectedRequest.agent_id && (
                      <Descriptions.Item label="处理 Agent">
                        <Text copyable style={{ fontFamily: 'monospace', fontSize: '12px' }}>
                          {selectedRequest.agent_id}
                        </Text>
                      </Descriptions.Item>
                    )}
                    <Descriptions.Item label="创建时间">
                      {new Date(selectedRequest.created_at).toLocaleString('zh-CN')}
                    </Descriptions.Item>
                  </Descriptions>
                ),
              },
              {
                key: 'request',
                label: '请求内容',
                children: (
                  <div>
                    <Divider orientation="left" style={{ color: 'rgba(0, 150, 255, 0.8)' }}>请求头</Divider>
                    {selectedRequest.headers && Object.keys(selectedRequest.headers).length > 0 ? (
                      <Descriptions className="tech-descriptions" bordered column={1} size="small">
                        {Object.entries(selectedRequest.headers).map(([key, value]) => (
                          <Descriptions.Item key={key} label={key}>
                            <Text copyable>{String(value || '')}</Text>
                          </Descriptions.Item>
                        ))}
                      </Descriptions>
                    ) : (
                      <Text type="secondary">无请求头</Text>
                    )}
                    <Divider orientation="left" style={{ color: 'rgba(0, 150, 255, 0.8)' }}>请求体</Divider>
                    <TextArea
                      className="tech-textarea"
                      value={selectedRequest.body || ''}
                      readOnly
                      autoSize={{ minRows: 5, maxRows: 15 }}
                      style={{ fontFamily: 'monospace', fontSize: '12px' }}
                    />
                    <div style={{ marginTop: 8, textAlign: 'right' }}>
                      <Text type="secondary">
                        大小: {selectedRequest.body_size || 0} 字节
                      </Text>
                    </div>
                  </div>
                ),
              },
              {
                key: 'response',
                label: '响应内容',
                children: selectedRequest.response ? (
                  <div>
                    <Descriptions className="tech-descriptions" bordered column={1} style={{ marginBottom: 16 }}>
                      <Descriptions.Item label="状态码">
                        <Tag
                          className="tech-tag"
                          color={
                            selectedRequest.response.status_code >= 200 &&
                            selectedRequest.response.status_code < 300
                              ? 'green'
                              : selectedRequest.response.status_code >= 400
                              ? 'red'
                              : 'orange'
                          }
                        >
                          {selectedRequest.response.status_code}
                        </Tag>
                      </Descriptions.Item>
                      {selectedRequest.response.error_message && (
                        <Descriptions.Item label="错误信息">
                          <Text type="danger">{selectedRequest.response.error_message}</Text>
                        </Descriptions.Item>
                      )}
                      <Descriptions.Item label="响应时间">
                        {new Date(selectedRequest.response.created_at).toLocaleString('zh-CN')}
                      </Descriptions.Item>
                    </Descriptions>
                    <Divider orientation="left" style={{ color: 'rgba(0, 150, 255, 0.8)' }}>响应头</Divider>
                    {selectedRequest.response.headers &&
                    Object.keys(selectedRequest.response.headers).length > 0 ? (
                      <Descriptions className="tech-descriptions" bordered column={1} size="small">
                        {Object.entries(selectedRequest.response.headers).map(([key, value]) => (
                          <Descriptions.Item key={key} label={key}>
                            <Text copyable>{String(value || '')}</Text>
                          </Descriptions.Item>
                        ))}
                      </Descriptions>
                    ) : (
                      <Text type="secondary">无响应头</Text>
                    )}
                    <Divider orientation="left" style={{ color: 'rgba(0, 150, 255, 0.8)' }}>响应体</Divider>
                    <TextArea
                      className="tech-textarea"
                      value={selectedRequest.response.body || ''}
                      readOnly
                      autoSize={{ minRows: 5, maxRows: 20 }}
                      style={{ fontFamily: 'monospace', fontSize: '12px' }}
                    />
                    <div style={{ marginTop: 8, textAlign: 'right' }}>
                      <Text type="secondary">
                        大小: {selectedRequest.response.body_size || 0} 字节
                      </Text>
                    </div>
                  </div>
                ) : (
                  <Text type="secondary">暂无响应数据</Text>
                ),
              },
            ]}
          />
        )}
      </Modal>
    </div>
  )
}

export default RequestRecords

