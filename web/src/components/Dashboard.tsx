import React, { useState } from 'react'
import { Layout, Tabs } from 'antd'
import {
  GlobalOutlined,
  UnorderedListOutlined,
  LogoutOutlined,
  FolderOutlined,
} from '@ant-design/icons'
import { useNavigate, useSearchParams } from 'react-router-dom'
import GlobalConfig from './GlobalConfig'
import RequestRecords from './RequestRecords'
import ProjectManagement from './ProjectManagement'
import './Dashboard.css'

const { Header, Content } = Layout

const Dashboard: React.FC = () => {
  const [searchParams, setSearchParams] = useSearchParams()
  const [activeTab, setActiveTab] = useState(searchParams.get('tab') || 'projects')
  const navigate = useNavigate()

  const handleLogout = () => {
    localStorage.removeItem('token')
    localStorage.removeItem('username')
    navigate('/login')
  }

  const handleTabChange = (key: string) => {
    setActiveTab(key)
    const newParams = new URLSearchParams(searchParams)
    newParams.set('tab', key)
    // 清除项目参数
    newParams.delete('project')
    setSearchParams(newParams)
  }

  const tabItems = [
    {
      key: 'projects',
      label: '项目管理',
      icon: <FolderOutlined />,
      children: <ProjectManagement />,
    },
    {
      key: 'requests',
      label: '请求记录',
      icon: <UnorderedListOutlined />,
      children: <RequestRecords />,
    },
    {
      key: 'global',
      label: '全局配置',
      icon: <GlobalOutlined />,
      children: <GlobalConfig />,
    },
  ]

  const username = localStorage.getItem('username') || 'Admin'

  return (
    <div className="dashboard-container">
      <div className="dashboard-background" />
      <Layout style={{ minHeight: '100vh', background: 'transparent' }}>
        <Header className="dashboard-header" style={{ padding: '0 24px', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <div className="dashboard-title">
            Tunna 配置中心
          </div>
          <div className="dashboard-user-info">
            <span>{username}</span>
            <LogoutOutlined 
              className="dashboard-logout"
              onClick={handleLogout}
              title="退出登录"
            />
          </div>
        </Header>
        <Content className="dashboard-content">
          <Tabs
            className="tech-tabs"
            activeKey={activeTab}
            onChange={handleTabChange}
            items={tabItems}
            size="large"
          />
        </Content>
      </Layout>
    </div>
  )
}

export default Dashboard

