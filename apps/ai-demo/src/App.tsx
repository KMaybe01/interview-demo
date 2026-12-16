import { LogoutOutlined, UserOutlined } from '@ant-design/icons';
import { StyleProvider } from '@ant-design/cssinjs';
import type { ThemeMode } from '@interview-demo/shared-theme';
import { ThemeToggle, useThemeTransition } from '@interview-demo/shared-theme';
import { App as AntApp, Avatar, Button, ConfigProvider, Dropdown, Typography, theme } from 'antd';
import zhCN from 'antd/locale/zh_CN';
import { useCallback, useEffect, useState } from 'react';
import AIDemo from './AIDemo.tsx';
import Login from './components/Login.tsx';
import {
  AUTH_EVENT,
  clearTokens,
  getAccessToken,
  isAuthenticated,
  parseToken,
} from './services/auth.ts';
import { useThemeStore } from './stores/themeStore.ts';

const { Text } = Typography;

interface ThemeStoreState {
  mode: ThemeMode;
  toggle: () => void;
}

function App() {
  const mode = useThemeStore((s: ThemeStoreState) => s.mode);

  return (
    <ConfigProvider
      locale={zhCN}
      theme={{
        algorithm: mode === 'dark' ? theme.darkAlgorithm : theme.defaultAlgorithm,
        token: { colorPrimary: '#667eea' },
      }}
    >
      <StyleProvider layer>
        <AntApp>
          <style>{`html, body, #root { margin: 0; height: 100%; overflow: hidden; }`}</style>
          <ThemedLayout />
        </AntApp>
      </StyleProvider>
    </ConfigProvider>
  );
}

function ThemedLayout() {
  const { token } = theme.useToken();
  const mode = useThemeStore((s: ThemeStoreState) => s.mode);
  const toggleTheme = useThemeStore((s: ThemeStoreState) => s.toggle);
  const { handleToggleTheme, transitionOverlay } = useThemeTransition(mode, toggleTheme, {
    darkBg: '#141414',
    lightBg: '#ffffff',
  });
  const [authed, setAuthed] = useState(() => isAuthenticated());

  useEffect(() => {
    const sync = () => setAuthed(isAuthenticated());
    window.addEventListener(AUTH_EVENT, sync);
    window.addEventListener('storage', sync);
    return () => {
      window.removeEventListener(AUTH_EVENT, sync);
      window.removeEventListener('storage', sync);
    };
  }, []);

  const handleLogout = useCallback(() => {
    clearTokens();
  }, []);

  const accessToken = authed ? getAccessToken() : null;
  const username = (accessToken == null ? null : parseToken(accessToken)?.sub) ?? '用户';

  return (
    <div
      style={{
        display: 'flex',
        flexDirection: 'column',
        height: '100dvh',
        minHeight: 0,
        overflow: 'hidden',
      }}
    >
      <header
        style={{
          alignItems: 'center',
          background: token.colorBgContainer,
          borderBottom: `1px solid ${token.colorBorderSecondary}`,
          color: token.colorText,
          display: 'flex',
          justifyContent: 'space-between',
          padding: '8px 16px',
        }}
      >
        <h2 style={{ color: token.colorText, margin: 0 }}>AI Demo</h2>
        <div style={{ alignItems: 'center', display: 'flex', gap: 12 }}>
          <ThemeToggle mode={mode} onToggle={handleToggleTheme} />
          {authed && (
            <Dropdown
              menu={{
                items: [
                  {
                    icon: <LogoutOutlined />,
                    key: 'logout',
                    label: '退出登录',
                    onClick: handleLogout,
                  },
                ],
              }}
              placement="bottomRight"
            >
              <Button type="text" style={{ alignItems: 'center', display: 'flex', gap: 8 }}>
                <Avatar size={28} style={{ backgroundColor: token.colorPrimary }}>
                  {username ? username[0].toUpperCase() : <UserOutlined />}
                </Avatar>
                <Text style={{ color: token.colorText }}>{username}</Text>
              </Button>
            </Dropdown>
          )}
        </div>
      </header>
      <main style={{ flex: 1, minHeight: 0, overflow: 'hidden' }}>
        {authed ? <AIDemo /> : <Login />}
      </main>
      {transitionOverlay}
    </div>
  );
}

export default App;
