import React from 'react';
import { Card, Form, Input, Button, Typography, Space, message } from 'antd';
import { UserOutlined, LockOutlined } from '@ant-design/icons';
import { Link, useNavigate, useLocation } from 'react-router-dom';
import { useAuth } from '@/hooks';

const { Title, Text } = Typography;

const Login: React.FC = () => {
  const navigate = useNavigate();
  const location = useLocation();
  const { login, isLoading } = useAuth();

  // 获取redirect参数
  const from = (location.state as any)?.from?.pathname || '/';

  const onFinish = async (values: { employee_id: string; password: string }) => {
    try {
      await login(values.employee_id, values.password);
      message.success('登录成功');
      navigate(from, { replace: true });
    } catch (error) {
      // 错误已在API拦截器处理
    }
  };

  return (
    <div
      style={{
        minHeight: '100vh',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        background: '#f0f2f5',
      }}
    >
      <Card style={{ width: 400, boxShadow: '0 4px 12px rgba(0,0,0,0.1)' }}>
        <div style={{ textAlign: 'center', marginBottom: 32 }}>
          <Title level={3} style={{ margin: 0 }}>TOTP 服务中心</Title>
          <Text type="secondary">部门内部TOTP管理服务</Text>
        </div>

        <Form
          name="login"
          onFinish={onFinish}
          autoComplete="off"
          size="large"
        >
          <Form.Item
            name="employee_id"
            rules={[
              { required: true, message: '请输入工号' },
              { pattern: /^\d{6}$/, message: '工号必须是6位数字' },
            ]}
          >
            <Input
              prefix={<UserOutlined />}
              placeholder="工号（6位数字）"
              maxLength={6}
            />
          </Form.Item>

          <Form.Item
            name="password"
            rules={[
              { required: true, message: '请输入密码' },
              { min: 6, message: '密码至少6位' },
            ]}
          >
            <Input.Password
              prefix={<LockOutlined />}
              placeholder="密码"
            />
          </Form.Item>

          <Form.Item>
            <Button
              type="primary"
              htmlType="submit"
              loading={isLoading}
              block
            >
              登录
            </Button>
          </Form.Item>
        </Form>

        <div style={{ textAlign: 'center' }}>
          <Space>
            <Text type="secondary">还没有账号？</Text>
            <Link to="/register">立即注册</Link>
          </Space>
        </div>

        {/* SSO预留区域 */}
        <div style={{ marginTop: 24, textAlign: 'center' }}>
          <Text type="secondary" style={{ fontSize: 12 }}>
            SSO 登录（即将支持）
          </Text>
        </div>
      </Card>
    </div>
  );
};

export default Login;
