import React, { useEffect, useState } from 'react'
import {
  Form,
  Button,
  Card,
  Switch,
  InputNumber,
  Select,
  Input,
  message,
  Space,
  Divider,
} from 'antd'
import { SaveOutlined, ReloadOutlined } from '@ant-design/icons'
import { configApi, GlobalConfig } from '../api/client'

const GlobalConfig: React.FC = () => {
  const [form] = Form.useForm()
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    loadConfig()
  }, [])

  const loadConfig = async () => {
    try {
      const response = await configApi.getGlobalConfig()
      form.setFieldsValue(response.data)
    } catch (error: any) {
      message.error('加载配置失败: ' + (error.message || '未知错误'))
    }
  }

  const handleSubmit = async (values: any) => {
    setLoading(true)
    try {
      const config: GlobalConfig = values
      await configApi.updateGlobalConfig(config)
      message.success('配置更新成功')
      loadConfig()
    } catch (error: any) {
      message.error('更新配置失败: ' + (error.message || '未知错误'))
    } finally {
      setLoading(false)
    }
  }

  return (
    <Card className="tech-card" title={<span className="tech-title">全局配置</span>} style={{ maxWidth: 800, margin: '0 auto' }}>
      <Form
        form={form}
        layout="vertical"
        onFinish={handleSubmit}
        initialValues={{
          cleanup_success_hours: 1,
          log_level: 'info',
          client_listen_address: '0.0.0.0:8080',
          client_max_concurrent_requests: 100,
          client_poll_interval_ms: 50,
          agent_batch_size: 20,
          agent_poll_interval_ms: 50,
          agent_config_check_interval_ms: 1000,
        }}
      >
        <Form.Item
          label="自动清理成功请求（小时）"
          name="cleanup_success_hours"
          rules={[{ required: true, message: '请输入清理时间' }]}
        >
          <InputNumber className="tech-input-number" min={1} max={168} style={{ width: '100%' }} />
        </Form.Item>

        <Form.Item
          label="日志级别"
          name="log_level"
          rules={[{ required: true, message: '请选择日志级别' }]}
        >
          <Select className="tech-select">
            <Select.Option value="debug">Debug</Select.Option>
            <Select.Option value="info">Info</Select.Option>
            <Select.Option value="warn">Warn</Select.Option>
            <Select.Option value="error">Error</Select.Option>
          </Select>
        </Form.Item>

        <Divider>服务级别配置</Divider>

        <Form.Item
          label="Client 监听地址"
          name="client_listen_address"
          rules={[{ required: true, message: '请输入监听地址' }]}
          tooltip="Client 服务监听的地址和端口，更新后需要重启 Client 服务才能生效"
        >
          <Input className="tech-input" placeholder="0.0.0.0:8080" />
        </Form.Item>

        <Form.Item
          label="Client 最大并发请求数"
          name="client_max_concurrent_requests"
          rules={[{ required: true, message: '请输入最大并发请求数' }]}
          tooltip="Client 服务同时处理的最大请求数，更新后需要重启 Client 服务才能生效"
        >
          <InputNumber className="tech-input-number" min={1} max={10000} style={{ width: '100%' }} />
        </Form.Item>

        <Form.Item
          label="Client 轮询响应间隔（毫秒）"
          name="client_poll_interval_ms"
          rules={[{ required: true, message: '请输入轮询间隔' }]}
          tooltip="Client 轮询数据库获取响应的间隔时间，支持热更新"
        >
          <InputNumber className="tech-input-number" min={10} max={1000} style={{ width: '100%' }} />
        </Form.Item>

        <Form.Item
          label="Agent 批量拉取数量"
          name="agent_batch_size"
          rules={[{ required: true, message: '请输入批量拉取数量' }]}
          tooltip="Agent 每次从数据库拉取的请求数量，支持热更新"
        >
          <InputNumber className="tech-input-number" min={1} max={100} style={{ width: '100%' }} />
        </Form.Item>

        <Form.Item
          label="Agent 轮询间隔（毫秒）"
          name="agent_poll_interval_ms"
          rules={[{ required: true, message: '请输入轮询间隔' }]}
          tooltip="Agent 轮询数据库获取待处理请求的间隔时间，支持热更新"
        >
          <InputNumber className="tech-input-number" min={10} max={1000} style={{ width: '100%' }} />
        </Form.Item>

        <Form.Item
          label="Agent 配置检查周期（毫秒）"
          name="agent_config_check_interval_ms"
          rules={[{ required: true, message: '请输入配置检查周期' }]}
          tooltip="Agent 检查配置更新的周期时间，支持热更新。较小的值可以更快地响应配置变更，但会增加检查开销"
        >
          <InputNumber className="tech-input-number" min={100} max={10000} style={{ width: '100%' }} />
        </Form.Item>

        <Form.Item
          label="配置加密密钥（可选）"
          name="config_encryption_key"
          tooltip="用于加密配置敏感字段的密钥，留空则使用默认密钥或环境变量"
        >
          <Input.Password className="tech-input" placeholder="留空则使用默认密钥" />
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
    </Card>
  )
}

export default GlobalConfig

