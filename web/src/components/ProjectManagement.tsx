import React, { useEffect, useState } from 'react'
import {
  Table,
  Button,
  Modal,
  Form,
  Input,
  Switch,
  message,
  Space,
  Popconfirm,
  Tag,
  InputNumber,
  Divider,
} from 'antd'
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  SettingOutlined,
  SearchOutlined,
  SaveOutlined,
  ReloadOutlined,
} from '@ant-design/icons'
import { projectsApi, Project } from '../api/client'

const ProjectManagement: React.FC = () => {
  const [projects, setProjects] = useState<Project[]>([])
  const [loading, setLoading] = useState(false)
  const [modalVisible, setModalVisible] = useState(false)
  const [configModalVisible, setConfigModalVisible] = useState(false)
  const [editingProject, setEditingProject] = useState<Project | null>(null)
  const [configProject, setConfigProject] = useState<Project | null>(null)
  const [searchKeyword, setSearchKeyword] = useState<string>('')
  const [configForm] = Form.useForm()
  const [configLoading, setConfigLoading] = useState(false)
  const [form] = Form.useForm()

  useEffect(() => {
    loadProjects()
  }, [searchKeyword])

  // 监听配置弹窗打开状态，确保每次打开时都重新加载配置数据
  useEffect(() => {
    if (configModalVisible && configProject) {
      loadProjectConfigs(configProject.id)
    }
  }, [configModalVisible, configProject])

  const loadProjects = async () => {
    setLoading(true)
    try {
      const response = await projectsApi.listProjects(searchKeyword || undefined)
      setProjects(response.data.projects)
    } catch (error: any) {
      message.error('加载项目列表失败: ' + (error.message || '未知错误'))
    } finally {
      setLoading(false)
    }
  }

  const handleCreate = () => {
    setEditingProject(null)
    form.resetFields()
    form.setFieldsValue({ enabled: true })
    setModalVisible(true)
  }

  const handleEdit = (project: Project) => {
    setEditingProject(project)
    form.setFieldsValue(project)
    setModalVisible(true)
  }

  const handleDelete = async (id: number) => {
    try {
      await projectsApi.deleteProject(id)
      message.success('项目删除成功')
      loadProjects()
    } catch (error: any) {
      message.error('删除项目失败: ' + (error.message || '未知错误'))
    }
  }

  const handleConfig = (project: Project) => {
    setConfigProject(project)
    setConfigModalVisible(true)
  }

  const loadProjectConfigs = async (projectId: number) => {
    setConfigLoading(true)
    try {
      // 并行加载 Agent 和 Client 配置
      const [agentResponse, clientResponse] = await Promise.all([
        projectsApi.getProjectAgentConfig(projectId).catch(() => ({ data: null })),
        projectsApi.getProjectClientConfig(projectId).catch(() => ({ data: null })),
      ])

      const agentConfig = agentResponse.data
      const clientConfig = clientResponse.data

      // 设置表单值
      const formValues: any = {}

      // Agent 配置
      if (agentConfig) {
        formValues.allowed_targets = JSON.parse(agentConfig.allowed_targets || '[]').join('\n')
        formValues.request_timeout = agentConfig.request_timeout
        formValues.max_body_size_mb = agentConfig.max_body_size_mb
      } else {
        formValues.allowed_targets = ''
        formValues.request_timeout = 30
        formValues.max_body_size_mb = 1
      }

      // Client 配置
      if (clientConfig) {
        formValues.response_timeout = clientConfig.response_timeout
      } else {
        formValues.response_timeout = 60
      }

      configForm.setFieldsValue(formValues)
    } catch (error: any) {
      message.error('加载项目配置失败: ' + (error.message || '未知错误'))
    } finally {
      setConfigLoading(false)
    }
  }

  const handleConfigSubmit = async (values: any) => {
    if (!configProject) return

    setConfigLoading(true)
    try {
      // 准备 Agent 配置
      const allowedTargets = values.allowed_targets
        ? values.allowed_targets
            .split('\n')
            .map((t: string) => t.trim())
            .filter((t: string) => t.length > 0)
        : []

      const agentConfig = {
        project_id: configProject.id,
        allowed_targets: JSON.stringify(allowedTargets),
        request_timeout: values.request_timeout,
        max_body_size_mb: values.max_body_size_mb,
      }

      // 准备 Client 配置
      const clientConfig = {
        project_id: configProject.id,
        response_timeout: values.response_timeout,
      }

      // 并行保存配置
      await Promise.all([
        projectsApi.updateProjectAgentConfig(configProject.id, agentConfig),
        projectsApi.updateProjectClientConfig(configProject.id, clientConfig),
      ])

      message.success('项目配置保存成功')
      setConfigModalVisible(false)
      setConfigProject(null)
      loadProjects()
    } catch (error: any) {
      message.error('保存项目配置失败: ' + (error.message || '未知错误'))
    } finally {
      setConfigLoading(false)
    }
  }

  const handleSubmit = async (values: any) => {
    try {
      if (editingProject) {
        await projectsApi.updateProject(editingProject.id, values)
        message.success('项目更新成功')
      } else {
        await projectsApi.createProject(values)
        message.success('项目创建成功')
      }
      setModalVisible(false)
      loadProjects()
    } catch (error: any) {
      message.error((editingProject ? '更新' : '创建') + '项目失败: ' + (error.message || '未知错误'))
    }
  }

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
      width: 80,
    },
    {
      title: '项目名称',
      dataIndex: 'name',
      key: 'name',
    },
    {
      title: '描述',
      dataIndex: 'description',
      key: 'description',
      ellipsis: true,
    },
    {
      title: '状态',
      dataIndex: 'enabled',
      key: 'enabled',
      width: 100,
      render: (enabled: boolean) =>
        enabled ? (
          <Tag className="tech-tag" color="green">启用</Tag>
        ) : (
          <Tag className="tech-tag" color="red">禁用</Tag>
        ),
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
      width: 280,
      fixed: 'right' as const,
      render: (_: any, record: Project) => (
        <Space size="small">
          <Button
            type="link"
            icon={<SettingOutlined />}
            onClick={() => handleConfig(record)}
            style={{ color: '#0096ff', padding: '0 4px' }}
          >
            配置
          </Button>
          <Button
            type="link"
            icon={<EditOutlined />}
            onClick={() => handleEdit(record)}
            style={{ color: '#0096ff', padding: '0 4px' }}
          >
            编辑
          </Button>
          <Popconfirm
            title="确定要删除这个项目吗？"
            onConfirm={() => handleDelete(record.id)}
            okText="确定"
            cancelText="取消"
          >
            <Button
              type="link"
              danger
              icon={<DeleteOutlined />}
              style={{ padding: '0 4px' }}
            >
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
        <h2 className="tech-title" style={{ margin: 0 }}>项目管理</h2>
        <Space size="middle">
          <Input
            className="tech-input project-search-input"
            placeholder="搜索项目名称或描述"
            prefix={<SearchOutlined style={{ color: 'rgba(255, 255, 255, 0.5)' }} />}
            value={searchKeyword}
            onChange={(e) => setSearchKeyword(e.target.value)}
            allowClear
            size="large"
            style={{ 
              width: 320,
            }}
            styles={{
              input: {
                background: 'transparent !important',
                border: 'none !important',
                boxShadow: 'none !important',
              }
            }}
          />
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={handleCreate}
            className="tech-button"
            size="large"
          >
            新建项目
          </Button>
        </Space>
      </div>
      <Table
        className="tech-table tech-scrollbar"
        columns={columns}
        dataSource={projects}
        rowKey="id"
        loading={loading}
        scroll={{ x: 'max-content' }}
        pagination={{
          showSizeChanger: true,
          showQuickJumper: true,
          showTotal: (total) => (
            <span style={{ color: 'rgba(255, 255, 255, 0.8)' }}>共 {total} 个项目</span>
          ),
        }}
      />

      <Modal
        className="tech-modal"
        title={<span className="tech-title">{editingProject ? '编辑项目' : '新建项目'}</span>}
        open={modalVisible}
        onCancel={() => setModalVisible(false)}
        footer={null}
        width={600}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={handleSubmit}
          initialValues={{ enabled: true }}
        >
          <Form.Item
            label="项目名称"
            name="name"
            rules={[{ required: true, message: '请输入项目名称' }]}
          >
            <Input className="tech-input" placeholder="请输入项目名称" />
          </Form.Item>

          <Form.Item
            label="项目描述"
            name="description"
          >
            <Input.TextArea
              className="tech-textarea"
              rows={4}
              placeholder="请输入项目描述（可选）"
            />
          </Form.Item>

          <Form.Item
            label="启用状态"
            name="enabled"
            valuePropName="checked"
          >
            <Switch className="tech-switch" />
          </Form.Item>

          <Form.Item>
            <Space>
              <Button
                type="primary"
                htmlType="submit"
                className="tech-button"
              >
                {editingProject ? '更新' : '创建'}
              </Button>
              <Button onClick={() => setModalVisible(false)} className="tech-button">
                取消
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        className="tech-modal"
        title={
          <span className="tech-title">
            项目配置 - {configProject?.name}
          </span>
        }
        open={configModalVisible}
        onCancel={() => {
          setConfigModalVisible(false)
          setConfigProject(null)
          configForm.resetFields()
        }}
        footer={null}
        width={900}
        style={{ top: 20 }}
        bodyStyle={{ maxHeight: 'calc(100vh - 100px)', overflowY: 'auto' }}
        destroyOnClose={true}
      >
        {configProject && (
          <Form
            form={configForm}
            layout="vertical"
            onFinish={handleConfigSubmit}
            initialValues={{
              request_timeout: 30,
              max_body_size_mb: 1,
              response_timeout: 60,
            }}
          >
            <Divider orientation="left">Agent 配置</Divider>

            <Form.Item
              label="目标服务白名单"
              name="allowed_targets"
              tooltip="每行一个目标，可以是完整 URL 或目标名称。此项目的请求只能访问这些目标服务"
            >
              <Input.TextArea className="tech-textarea" rows={5} placeholder="http://localhost:8080" />
            </Form.Item>

            <Form.Item
              label="请求超时（秒）"
              name="request_timeout"
              rules={[{ required: true, message: '请输入请求超时时间' }]}
            >
              <InputNumber className="tech-input-number" min={1} max={300} style={{ width: '100%' }} />
            </Form.Item>

            <Form.Item
              label="最大 Body 大小（MB）"
              name="max_body_size_mb"
              rules={[{ required: true, message: '请输入最大 Body 大小' }]}
            >
              <InputNumber className="tech-input-number" min={1} max={100} style={{ width: '100%' }} />
            </Form.Item>

            <Divider orientation="left">Client 配置</Divider>

            <Form.Item
              label="响应超时（秒）"
              name="response_timeout"
              rules={[{ required: true, message: '请输入响应超时时间' }]}
            >
              <InputNumber className="tech-input-number" min={1} max={600} style={{ width: '100%' }} />
            </Form.Item>

            <Form.Item>
              <Space>
                <Button
                  type="primary"
                  htmlType="submit"
                  icon={<SaveOutlined />}
                  loading={configLoading}
                  className="tech-button"
                >
                  保存配置
                </Button>
                <Button
                  icon={<ReloadOutlined />}
                  onClick={() => configProject && loadProjectConfigs(configProject.id)}
                  className="tech-button"
                >
                  重新加载
                </Button>
                <Button onClick={() => setConfigModalVisible(false)} className="tech-button">
                  取消
                </Button>
              </Space>
            </Form.Item>
          </Form>
        )}
      </Modal>
    </div>
  )
}

export default ProjectManagement

