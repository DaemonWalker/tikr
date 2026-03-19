import React, { useEffect, useState } from 'react';
import {
  Tabs,
  Card,
  Form,
  Input,
  Button,
  Descriptions,
  Tag,
  Table,
  Typography,
  Space,
  message,
} from 'antd';
import { SaveOutlined, SafetyOutlined, HistoryOutlined } from '@ant-design/icons';
import { useAuthStore } from '@/store';
import { authApi } from '@/api';
import { fromNow, formatDateTime } from '@/utils/time';
import type { LoginLog } from '@/types';

const { Title } = Typography;


const Settings: React.FC = () => {
  const { user, logout } = useAuthStore();
  const [passwordForm] = Form.useForm();
  const [logs, setLogs] = useState<LoginLog[]>([]);
  const [logsLoading, setLogsLoading] = useState(false);

  useEffect(() => {
    fetchLoginLogs();
  }, []);

  const fetchLoginLogs = async () => {
    setLogsLoading(true);
    try {
      const data = await authApi.getLoginLogs({ page: 1, page_size: 20 });
      setLogs(data.items);
    } catch (error) {
      // 错误已在API拦截器处理
    } finally {
      setLogsLoading(false);
    }
  };

  const handleChangePassword = async (values: {
    old_password: string;
    new_password: string;
  }) => {
    try {
      await authApi.changePassword(values);
      message.success('密码已修改，请重新登录');
      passwordForm.resetFields();
      // 延迟登出，让用户看到提示
      setTimeout(() => {
        logout();
        window.location.href = '/login';
      }, 1500);
    } catch (error) {
      // 错误已在API拦截器处理
    }
  };

  const isSSOUser = user?.sso_provider !== 'local';

  const logColumns = [
    {
      title: '时间',
      dataIndex: 'created_at',
      key: 'created_at',
      render: (text: string) => formatDateTime(text),
    },
    {
      title: 'IP地址',
      dataIndex: 'ip_address',
      key: 'ip_address',
    },
    {
      title: '设备',
      dataIndex: 'user_agent',
      key: 'user_agent',
      ellipsis: true,
      render: (text: string) => {
        // 简化User-Agent显示
        if (text.includes('Chrome')) return 'Chrome';
        if (text.includes('Firefox')) return 'Firefox';
        if (text.includes('Safari')) return 'Safari';
        if (text.includes('Edge')) return 'Edge';
        return '其他浏览器';
      },
    },
    {
      title: '状态',
      dataIndex: 'success',
      key: 'success',
      render: (success: boolean) => (
        <Tag color={success ? 'success' : 'error'}>
          {success ? '成功' : '失败'}
        </Tag>
      ),
    },
  ];

  return (
    <div>
      <Title level={4} style={{ marginBottom: 24 }}>
        个人设置
      </Title>

      <Tabs
        defaultActiveKey="profile"
        items={[
          {
            key: 'profile',
            label: (
              <span>
                <SafetyOutlined />
                账号信息
              </span>
            ),
            children: (
              <Space direction="vertical" style={{ width: '100%' }} size="large">
                <Card title="基本信息">
                  <Descriptions bordered column={2}>
                    <Descriptions.Item label="工号">
                      {user?.employee_id}
                    </Descriptions.Item>
                    <Descriptions.Item label="角色">
                      <Tag color={user?.role === 'admin' ? 'red' : 'blue'}>
                        {user?.role === 'admin' ? '管理员' : '普通用户'}
                      </Tag>
                    </Descriptions.Item>
                    <Descriptions.Item label="认证方式">
                      {user?.sso_provider === 'local' ? '本地账号' : user?.sso_provider}
                    </Descriptions.Item>
                    <Descriptions.Item label="注册时间">
                      {user?.created_at ? formatDateTime(user.created_at) : '-'}
                    </Descriptions.Item>
                    <Descriptions.Item label="最后登录">
                      {user?.last_login_at
                        ? `${fromNow(user.last_login_at)} (${formatDateTime(user.last_login_at)})`
                        : '从未登录'}
                    </Descriptions.Item>
                  </Descriptions>
                </Card>

                {!isSSOUser && (
                  <Card title="修改密码">
                    <Form
                      form={passwordForm}
                      layout="vertical"
                      onFinish={handleChangePassword}
                      style={{ maxWidth: 400 }}
                    >
                      <Form.Item
                        name="old_password"
                        label="原密码"
                        rules={[{ required: true, message: '请输入原密码' }]}
                      >
                        <Input.Password placeholder="原密码" />
                      </Form.Item>

                      <Form.Item
                        name="new_password"
                        label="新密码"
                        rules={[
                          { required: true, message: '请输入新密码' },
                          { min: 6, message: '密码至少6位' },
                        ]}
                      >
                        <Input.Password placeholder="新密码（6-20位）" />
                      </Form.Item>

                      <Form.Item
                        name="confirm_password"
                        label="确认新密码"
                        dependencies={['new_password']}
                        rules={[
                          { required: true, message: '请确认新密码' },
                          ({ getFieldValue }) => ({
                            validator(_, value) {
                              if (!value || getFieldValue('new_password') === value) {
                                return Promise.resolve();
                              }
                              return Promise.reject(new Error('两次输入的密码不一致'));
                            },
                          }),
                        ]}
                      >
                        <Input.Password placeholder="确认新密码" />
                      </Form.Item>

                      <Form.Item>
                        <Button type="primary" htmlType="submit" icon={<SaveOutlined />}>
                          修改密码
                        </Button>
                      </Form.Item>
                    </Form>
                  </Card>
                )}
              </Space>
            ),
          },
          {
            key: 'logs',
            label: (
              <span>
                <HistoryOutlined />
                登录日志
              </span>
            ),
            children: (
              <Card>
                <Table
                  columns={logColumns}
                  dataSource={logs}
                  loading={logsLoading}
                  rowKey="id"
                  pagination={false}
                  size="small"
                />
              </Card>
            ),
          },
        ]}
      />
    </div>
  );
};

export default Settings;
