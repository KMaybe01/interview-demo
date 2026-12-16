import { LockOutlined, UserOutlined } from '@ant-design/icons';
import { Alert, Button, Card, Form, Input, Typography } from 'antd';
import { useCallback, useState } from 'react';
import { login } from '../services/auth.ts';

const { Title, Text } = Typography;

export default function Login() {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = useCallback(async (values: { username: string; password: string }) => {
    setLoading(true);
    setError(null);
    try {
      await login(values.username, values.password);
    } catch (error_) {
      setError(error_ instanceof Error ? error_.message : '登录失败');
    } finally {
      setLoading(false);
    }
  }, []);

  return (
    <div
      style={{
        alignItems: 'center',
        display: 'flex',
        height: '100%',
        justifyContent: 'center',
        padding: 24,
      }}
    >
      <Card style={{ width: 360 }} styles={{ body: { padding: 28 } }}>
        <Title level={3} style={{ marginTop: 0, textAlign: 'center' }}>
          AI Demo 登录
        </Title>
        <Text type="secondary" style={{ display: 'block', marginBottom: 20, textAlign: 'center' }}>
          使用后端管理员账号登录
        </Text>
        {error != null && (
          <Alert type="error" message={error} showIcon style={{ marginBottom: 16 }} />
        )}
        <Form
          onFinish={handleSubmit}
          initialValues={{ password: 'admin123', username: 'admin' }}
          autoComplete="off"
          size="large"
        >
          <Form.Item name="username" rules={[{ message: '请输入用户名', required: true }]}>
            <Input prefix={<UserOutlined />} placeholder="用户名" />
          </Form.Item>
          <Form.Item name="password" rules={[{ message: '请输入密码', required: true }]}>
            <Input.Password prefix={<LockOutlined />} placeholder="密码" />
          </Form.Item>
          <Button type="primary" htmlType="submit" block loading={loading}>
            登录
          </Button>
        </Form>
      </Card>
    </div>
  );
}
