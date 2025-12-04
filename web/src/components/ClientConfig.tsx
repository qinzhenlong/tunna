import React, { useEffect, useState } from 'react'
import {
  Form,
  Input,
  Button,
  Card,
  Switch,
  InputNumber,
  message,
  Space,
  Select,
  Tag,
} from 'antd'
import { SaveOutlined, ReloadOutlined } from '@ant-design/icons'
import { configApi, projectsApi, Project } from '../api/client'

interface ClientConfigProps {
  projectId?: number
  hideProjectSelector?: boolean
  onSaveSuccess?: () => void
}

const ClientConfig: React.FC<ClientConfigProps> = ({ projectId: propProjectId, hideProjectSelector = false, onSaveSuccess }) => {
  const [form] = Form.useForm()
  const [loading, setLoading] = useState(false)
  const [projects, setProjects] = useState<Project[]>([])
  const [selectedProjectId, setSelectedProjectId] = useState<number | undefined>(propProjectId)

  useEffect(() => {
    loadProjects()
  }, [])

  // 监听 propProjectId 变化，每次有值时都重新加载配置
  useEffect(() => {
    if (propProjectId !== undefined) {
      setSelectedProjectId(propProjectId)
      // 每次 propProjectId 有值时都重新加载配置
      loadConfigForProject(propProjectId)
    }
  }, [propProjectId])

  const loadProjects = async () => {
    try {
      const response = await projectsApi.listProjects()
      setProjects(response.data.projects)
      if (propProjectId) {
        setSelectedProjectId(propProjectId)
      }
    } catch (error: any) {
      message.error('加载项目列表失败: ' + (error.message || '未知错误'))
    }
  }

  // 为指定项目加载配置
  const loadConfigForProject = async (projectId: number) => {
    setLoading(true)
    try {
      const response = await projectsApi.getProjectClientConfig(projectId)
      if (response.data) {
        form.setFieldsValue(response.data)
      } else {
        // 项目配置不存在，使用默认值
        form.setFieldsValue({
          response_timeout: 60,
        })
      }
    } catch (error: any) {
      // 404 表示配置不存在，使用默认值，不显示错误
      const status = error?.response?.status || error?.status
      if (status === 404) {
        // 静默处理，使用默认值
        form.setFieldsValue({
          response_timeout: 60,
        })
        // 不显示错误消息，因为这是正常情况（配置不存在时使用默认值）
        return // 直接返回，不继续执行
      }
      // 其他错误才显示错误消息
      const errorMsg = error?.response?.data?.error || error?.message || '未知错误'
      message.error('加载项目配置失败: ' + errorMsg)
    } finally {
      setLoading(false)
    }
  }

  const loadConfig = async () => {
    if (selectedProjectId === undefined) {
      // 全局配置已移除，Client 配置现在是项目特定的
      // 重置表单为默认值
      form.setFieldsValue({
        response_timeout: 60,
      })
    } else {
      // 加载项目配置
      try {
        const response = await projectsApi.getProjectClientConfig(selectedProjectId)
        if (response.data) {
          form.setFieldsValue(response.data)
        } else {
          // 项目配置不存在，使用默认值
          form.setFieldsValue({
            response_timeout: 60,
          })
        }
      } catch (error: any) {
        // 404 表示配置不存在，使用默认值，不显示错误
        const status = error?.response?.status || error?.status
        if (status === 404) {
          // 静默处理，使用默认值
          form.setFieldsValue({
            response_timeout: 60,
          })
          return // 直接返回，不继续执行
        }
        // 其他错误才显示错误消息
        const errorMsg = error?.response?.data?.error || error?.message || '未知错误'
        message.error('加载项目配置失败: ' + errorMsg)
      }
    }
  }

  const handleSubmit = async (values: any) => {
    if (selectedProjectId === undefined) {
      message.warning('请先选择项目，Client 配置现在是项目特定的')
      return
    }
    setLoading(true)
    try {
      // 更新项目配置
      const config = {
        project_id: selectedProjectId,
        ...values,
      }
      await projectsApi.updateProjectClientConfig(selectedProjectId, config)
      message.success('项目配置更新成功')
      loadConfig()
      if (onSaveSuccess) {
        onSaveSuccess()
      }
    } catch (error: any) {
      message.error('更新配置失败: ' + (error.message || '未知错误'))
    } finally {
      setLoading(false)
    }
  }

  const formContent = (
    <>
      {!hideProjectSelector && (
        <div style={{ marginBottom: 16 }}>
          <Space>
            <span style={{ color: 'rgba(255, 255, 255, 0.8)' }}>选择项目:</span>
            <Select
              className="tech-select"
              style={{ width: 200 }}
              placeholder="选择项目（留空为全局配置）"
              allowClear
              value={selectedProjectId}
              onChange={(value) => setSelectedProjectId(value)}
            >
              {projects.map((project) => (
                <Select.Option key={project.id} value={project.id}>
                  {project.name}
                </Select.Option>
              ))}
            </Select>
            {selectedProjectId && (
              <Tag color="blue">项目 ID: {selectedProjectId}</Tag>
            )}
            {selectedProjectId === undefined && (
              <Tag color="purple">全局配置</Tag>
            )}
          </Space>
        </div>
      )}
      {hideProjectSelector && selectedProjectId && (
        <div style={{ marginBottom: 16 }}>
          <Tag color="blue">项目 ID: {selectedProjectId}</Tag>
        </div>
      )}
      <Form
        form={form}
        layout="vertical"
        onFinish={handleSubmit}
        initialValues={{
          response_timeout: 60,
        }}
      >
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
              loading={loading}
              className="tech-button"
            >
              保存配置
            </Button>
            <Button icon={<ReloadOutlined />} onClick={loadConfig} className="tech-button">
              重新加载
            </Button>
          </Space>
        </Form.Item>
      </Form>
    </>
  )

  if (hideProjectSelector) {
    return formContent
  }

  return (
    <Card className="tech-card" title={<span className="tech-title">Client 配置</span>} style={{ maxWidth: 800, margin: '0 auto' }}>
      {formContent}
    </Card>
  )
}

export default ClientConfig

