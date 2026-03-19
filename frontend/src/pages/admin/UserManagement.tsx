import React, { useEffect, useState } from 'react';
import {
  Card,
  Table,
  Input,
  Select,
  Button,
  Tag,
  Switch,
  Popconfirm,
  Space,
  Typography,
  Modal,
  message,
} from 'antd';
import { SearchOutlined, ReloadOutlined, EyeOutlined } from '@ant-design/icons';
import { useAuthStore } from '@/store';
import { adminApi } from '@/api';
import { formatDateTime, fromNow } from '@/utils/time';
import type { User, LoginLog } from '@/types';

const { Title, Text } = Typography;
const { Option } = Select;

const UserManagement: React.FC = () => {
  const { user: currentUser } = useAuthStore();
  const [users, setUsers] = useState<User[]>([]);
  const [loading, setLoading] = useState(false);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [filters, setFilters] = useState({
    keyword: '',
    role: undefined as string | undefined,
    is_active: undefined as boolean | undefined,
  });

  const [logModalVisible, setLogModalVisible] = useState(false);
  const [selectedUser, setSelectedUser] = useState<User | null>(null);
  const [userLogs, setUserLogs] = useState<LoginLog[]>([]);
  const [logsLoading, setLogsLoading] = useState(false);

  useEffect(() => {
    fetchUsers();
  }, [page, pageSize, filters]);

  const fetchUsers = async () => {
    setLoading(true);
    try {
      const data = await adminApi.getUsers({
        page,
        page_size: pageSize,
        ...filters,
      });
      setUsers(data.items);
      setTotal(data.total);
    } catch (error) {
      // 错误已在API拦截器处理
    } finally {
      setLoading(false);
    }
  };

  const handleStatusChange = async (userId: number, isActive: boolean) => {
    try {
      await adminApi.updateUser(userId, { is_active: isActive });
      message.success(isActive ? '已启用' : '已禁用');
      fetchUsers();
    } catch (error) {
      // 错误已在API拦截器处理
    }
  };

  const handleResetPassword = async (userId: number) => {
    try {
      await adminApi.resetPassword(userId);
      message.success('密码已重置为工号');
    } catch (error) {
      // 错误已在API拦截器处理
    }
  };

  const handleViewLogs = async (user: User) => {
    setSelectedUser(user);
    setLogModalVisible(true);
    setLogsLoading(true);
    try {
      const data = await adminApi.getUserLogs(user.id, { page: 1, page_size: 50 });
      setUserLogs(data.items);
    } catch (error) {
      // 错误已在API拦截器处理
    } finally {
      setLogsLoading(false);
    }
  };

  const columns = [
    {
      title: '工号',
      dataIndex: 'employee_id',
      key: 'employee_id',
    },
    {
      title: '角色',
      dataIndex: 'role',
      key: 'role',
      render: (role: string) => (
        <Tag color={role === 'admin' ? 'red' : 'blue'}>
          {role === 'admin' ? '管理员' : '普通用户'}
        </Tag>
      ),
    },
    {
      title: '认证方式',
      dataIndex: 'sso_provider',
      key: 'sso_provider',
      render: (provider: string) =>
        provider === 'local' ? '本地' : provider,
    },
    {
      title: '状态',
      dataIndex: 'is_active',
      key: 'is_active',
      render: (isActive: boolean, record: User) => (
        <Switch
          checked={isActive}
          onChange={(checked) => handleStatusChange(record.id, checked)}
          disabled={record.id === currentUser?.id}
        />
      ),
    },
    {
      title: '最后登录',
      dataIndex: 'last_login_at',
      key: 'last_login_at',
      render: (text: string) =>
        text ? `${fromNow(text)}` : '从未登录',
    },
    {
      title: '注册时间',
      dataIndex: 'created_at',
      key: 'created_at',
      render: (text: string) => formatDateTime(text),
    },
    {
      title: '操作',
      key: 'action',
      render: (_: any, record: User) => (
        <Space>
          <Button
            type="link"
            icon={<EyeOutlined />}
            onClick={() => handleViewLogs(record)}
          >
            日志
          </Button>
          <Popconfirm
            title="确定要重置密码吗？"
            description={`密码将重置为工号 ${record.employee_id}`}
            onConfirm={() => handleResetPassword(record.id)}
            okText="重置"
            cancelText="取消"
            disabled={record.id === currentUser?.id}
          >
            <Button
              type="link"
              danger
              disabled={record.id === currentUser?.id}
            >
              重置密码
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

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
      title: '状态',
      dataIndex: 'success',
      key: 'success',
      render: (success: boolean) => (
        <Tag color={success ? 'success' : 'error'}>
          {success ? '成功' : '失败'}
        </Tag>
      ),
    },
    {
      title: '失败原因',
      dataIndex: 'fail_reason',
      key: 'fail_reason',
    },
  ];

  return (
    <div>
      <Title level={4} style={{ marginBottom: 24 }}>
        用户管理
      </Title>

      <Card style={{ marginBottom: 24 }}>
        <Space wrap>
          <Input
            placeholder="搜索工号"
            prefix={<SearchOutlined />}
            value={filters.keyword}
            onChange={(e) =>
              setFilters({ ...filters, keyword: e.target.value })
            }
            style={{ width: 200 }}
            allowClear
          />
          <Select
            placeholder="角色"
            value={filters.role}
            onChange={(value) => setFilters({ ...filters, role: value })}
            style={{ width: 120 }}
            allowClear
          >
            <Option value="user">普通用户</Option>
            <Option value="admin">管理员</Option>
          </Select>
          <Select
            placeholder="状态"
            value={filters.is_active}
            onChange={(value) =>
              setFilters({ ...filters, is_active: value })
            }
            style={{ width: 120 }}
            allowClear
          >
            <Option value={true}>启用</Option>
            <Option value={false}>禁用</Option>
          </Select>
          <Button icon={<ReloadOutlined />} onClick={fetchUsers}>
            刷新
          </Button>
        </Space>
      </Card>

      <Card>
        <Table
          columns={columns}
          dataSource={users}
          loading={loading}
          rowKey="id"
          pagination={{
            current: page,
            pageSize: pageSize,
            total: total,
            onChange: (p, ps) => {
              setPage(p);
              setPageSize(ps || 20);
            },
          }}
        />
      </Card>

      <Modal
        title={`${selectedUser?.employee_id} 的登录日志`}
        open={logModalVisible}
        onCancel={() => setLogModalVisible(false)}
        footer={null}
        width={800}
      >
        <Table
          columns={logColumns}
          dataSource={userLogs}
          loading={logsLoading}
          rowKey="id"
          size="small"
          pagination={false}
        />
      </Modal>
    </div>
  );
};

export default UserManagement;
