import React from 'react'
import ReactDOM from 'react-dom/client'
import { ConfigProvider } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import App from './App'
import './index.css'
import './styles/tech-theme.css'

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <ConfigProvider 
      locale={zhCN}
      theme={{
        token: {
          colorPrimary: '#0096ff',
          colorBgContainer: 'rgba(15, 20, 35, 0.9)',
          colorBgElevated: 'rgba(15, 20, 35, 0.95)',
          colorText: 'rgba(255, 255, 255, 0.9)',
          colorTextSecondary: 'rgba(255, 255, 255, 0.6)',
          colorBorder: 'rgba(0, 150, 255, 0.3)',
          colorBorderSecondary: 'rgba(0, 150, 255, 0.1)',
          borderRadius: 8,
          boxShadow: '0 8px 32px rgba(0, 0, 0, 0.5)',
        },
        components: {
          Card: {
            colorBgContainer: 'rgba(15, 20, 35, 0.9)',
            colorBorderSecondary: 'rgba(0, 150, 255, 0.3)',
          },
          Table: {
            colorBgContainer: 'transparent',
            colorText: 'rgba(255, 255, 255, 0.9)',
            colorTextHeading: 'rgba(255, 255, 255, 0.9)',
            colorBorderSecondary: 'rgba(0, 150, 255, 0.1)',
          },
          Input: {
            colorBgContainer: 'rgba(255, 255, 255, 0.05)',
            colorText: 'rgba(255, 255, 255, 0.9)',
            colorBorder: 'rgba(0, 150, 255, 0.3)',
          },
          Select: {
            colorBgContainer: 'rgba(255, 255, 255, 0.05)',
            colorText: 'rgba(255, 255, 255, 0.9)',
            colorBorder: 'rgba(0, 150, 255, 0.3)',
          },
          Button: {
            colorPrimary: '#0096ff',
            colorPrimaryHover: '#0066cc',
          },
          Modal: {
            contentBg: 'rgba(15, 20, 35, 0.95)',
            headerBg: 'transparent',
            colorText: 'rgba(255, 255, 255, 0.9)',
          },
          Tabs: {
            colorText: 'rgba(255, 255, 255, 0.6)',
            colorTextActive: '#0096ff',
            colorBorderSecondary: 'rgba(0, 150, 255, 0.3)',
          },
        },
      }}
    >
      <App />
    </ConfigProvider>
  </React.StrictMode>,
)

