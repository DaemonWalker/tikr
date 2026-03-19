import React, { useEffect, useState } from 'react';
import {
  Card,
  Form,
  Input,
  Button,
  Typography,
  Space,
  message,
  Popconfirm,
  Skeleton,
} from 'antd';
import {
  ArrowLeftOutlined,
  SaveOutlined,
  DeleteOutlined,
} from '@ant-design/icons';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { useTOTPRefresh } from '@/hooks';
import { useTOTPStore } from '@/store';
import { totpApi } from '@/api';
import { TOTPCodeCard } from '@/components';

const { Title, Text } = Typography;

const EditTOTP: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { updateItem, deleteItem } = useTOTPStore();
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(true);
  const [item, setItem] = useState<any>(null);

  const numericId = Number(id);
  const isValidId = Number.isFinite(numericId) && numericId > 0;

  const { code } = useTOTPRefresh({ id: numericId });

  useEffect(() => {
    if (!isValidId) {
      message.error('无效的ID');
      navigate('/');
      return;
    }

    const fetchItem = async () => {
      try {
        const data = await totpApi.getById(numericId);
        setItem(data);
        form.setFieldsValue({
          name: data.name,
          description: data.description,
          issuer: data.issuer,
          algorithm: data.algorithm,
          digits: data.digits,
          period: data.period,
        });
      } catch (error) {
        message.error('获取数据失败');
        navigate('/');
      } finally {
        setLoading(false);
      }
    };
    fetchItem();
  }, [id, form, navigate, numericId, isValidId]);

  const onFinish = async (values: { name: string; description?: string }) => {
    if (!isValidId) {
      message.error('无效的ID');
      return;
    }
    try {
      await updateItem(numericId, values);
      message.success('保存成功');
      navigate('/');
    } catch (error) {
      // 错误已在API拦截器处理
    }
  };

  const handleDelete = async () => {
    if (!isValidId) {
      message.error('无效的ID');
      return;
    }
    try {
      await deleteItem(numericId);
      message.success('删除成功');
      navigate('/');
    } catch (error) {
      // 错误已在API拦截器处理
    }
  };

  if (loading) {
    return <Skeleton active />;
  }

  return (
    <div>
      {/* 头部 */}
      <div style={{ marginBottom: 24 }}>
        <Link to="/">
          <Button type="link" icon={<ArrowLeftOutlined />}>
            返回
          </Button>
        </Link>
        <Title level={4} style={{ margin: '16px 0 0 0' }}>
          编辑TOTP
        </Title>
      </div>

      {/* 当前码预览 */}
      <Card title="当前验证码" style={{ marginBottom: 24 }}>
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            padding: 24,
            background: '#f6ffed',
            borderRadius: 8,
          }}
        >
          <Text
            style={{
              fontSize: 48,
              fontFamily: 'Roboto Mono, monospace',
              fontWeight: 600,
              letterSpacing: 8,
              color: '#52c41a',
            }}
          >
            {code}
          </Text>
        </div>
      </Card>

      {/* 编辑表单 */}
      <Card title="基本信息">
        <Form
          form={form}
          layout="vertical"
          onFinish={onFinish}
          autoComplete="off"
        >
          <Form.Item
            name="name"
            label="显示名称"
            rules={[
              { required: true, message: '请输入显示名称' },
              { max: 100, message: '最多100个字符' },
            ]}
          >
            <Input placeholder="自定义名称" />
          </Form.Item>

          <Form.Item
            name="description"
            label="备注"
            rules={[{ max: 500, message: '最多500个字符' }]}
          >
            <Input.TextArea placeholder="可选，添加备注信息" rows={3} />
          </Form.Item>

          <Form.Item name="issuer" label="服务商">
            <Input disabled />
          </Form.Item>

          <Form.Item label="算法/位数/周期">
            <Space>
              <Input value={item?.algorithm} disabled style={{ width: 100 }} />
              <Input value={`${item?.digits}位`} disabled style={{ width: 80 }} />
              <Input value={`${item?.period}秒`} disabled style={{ width: 80 }} />
            </Space>
          </Form.Item>

          <Form.Item>
            <Space>
              <Button type="primary" htmlType="submit" icon={<SaveOutlined />}>
                保存
              </Button>
              <Link to="/">
                <Button>取消</Button>
              </Link>
              <Popconfirm
                title="确定要删除吗？"
                description="删除后无法恢复"
                onConfirm={handleDelete}
                okText="删除"
                cancelText="取消"
                okButtonProps={{ danger: true }}
              >
                <Button danger icon={<DeleteOutlined />}>
                  删除
                </Button>
              </Popconfirm>
            </Space>
          </Form.Item>
        </Form>
      </Card>
    </div>
  );
};

export default EditTOTP;
