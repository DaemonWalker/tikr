import React, { useState } from 'react';
import {
  Card,
  Form,
  Input,
  Button,
  Tabs,
  Typography,
  Space,
  Alert,
  message,
  Row,
  Col,
} from 'antd';
import { ArrowLeftOutlined, SaveOutlined } from '@ant-design/icons';
import { Link, useNavigate } from 'react-router-dom';
import { QRCodeUploader } from '@/components';
import { useTOTPStore } from '@/store';
import type { QRCodeData } from '@/types';

const { Title, Text } = Typography;


const AddTOTP: React.FC = () => {
  const navigate = useNavigate();
  const { addItem } = useTOTPStore();
  const [form] = Form.useForm();
  const [activeTab, setActiveTab] = useState('qr');
  const [parsedData, setParsedData] = useState<QRCodeData | null>(null);

  const handleQRCodeSuccess = (data: QRCodeData) => {
    setParsedData(data);
    form.setFieldsValue({
      secret: data.secret,
      issuer: data.issuer,
      account: data.account,
      name: data.issuer && data.account
        ? `${data.issuer} (${data.account})`
        : data.issuer || data.account || '',
    });
    message.success('二维码解析成功');
  };

  const handleQRCodeError = (error: string) => {
    message.error(error);
    setParsedData(null);
  };

  const onFinish = async (values: {
    name: string;
    description?: string;
    secret: string;
    issuer?: string;
  }) => {
    try {
      await addItem({
        name: values.name,
        description: values.description,
        secret: values.secret,
        issuer: values.issuer,
        algorithm: parsedData?.algorithm || 'SHA1',
        digits: parsedData?.digits || 6,
        period: parsedData?.period || 30,
      });
      message.success('添加成功');
      navigate('/');
    } catch (error) {
      // 错误已在API拦截器处理
    }
  };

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
          添加TOTP
        </Title>
      </div>

      <Row gutter={24}>
        <Col xs={24} lg={12}>
          <Card title="导入方式">
            <Tabs
              activeKey={activeTab}
              onChange={setActiveTab}
              items={[
                {
                  key: 'qr',
                  label: '二维码导入',
                  children: (
                    <QRCodeUploader
                      onSuccess={handleQRCodeSuccess}
                      onError={handleQRCodeError}
                    />
                  ),
                },
                {
                  key: 'manual',
                  label: '手动输入',
                  children: (
                    <Alert
                      message="手动输入说明"
                      description="请输入Base32格式的密钥，通常由字母A-Z和数字2-7组成。"
                      type="info"
                      showIcon
                      style={{ marginBottom: 16 }}
                    />
                  ),
                },
              ]}
            />
          </Card>
        </Col>

        <Col xs={24} lg={12}>
          <Card title="信息确认">
            <Form
              form={form}
              layout="vertical"
              onFinish={onFinish}
              autoComplete="off"
            >
              <Form.Item
                name="secret"
                label="密钥"
                rules={[{ required: true, message: '请输入密钥' }]}
              >
                <Input.TextArea
                  placeholder="Base32格式的密钥"
                  rows={2}
                  disabled={activeTab === 'qr' && !!parsedData}
                />
              </Form.Item>

              <Form.Item name="issuer" label="服务商">
                <Input placeholder="如：Google, GitHub" disabled />
              </Form.Item>

              <Form.Item name="account" label="账号">
                <Input placeholder="如：username@example.com" disabled />
              </Form.Item>

              <Form.Item
                name="name"
                label="显示名称"
                rules={[
                  { required: true, message: '请输入显示名称' },
                  { max: 100, message: '最多100个字符' },
                ]}
              >
                <Input placeholder="自定义名称，如：公司邮箱" />
              </Form.Item>

              <Form.Item
                name="description"
                label="备注"
                rules={[{ max: 500, message: '最多500个字符' }]}
              >
                <Input.TextArea
                  placeholder="可选，添加备注信息"
                  rows={3}
                />
              </Form.Item>

              <Form.Item>
                <Space>
                  <Button type="primary" htmlType="submit" icon={<SaveOutlined />}>
                    保存
                  </Button>
                  <Link to="/">
                    <Button>取消</Button>
                  </Link>
                </Space>
              </Form.Item>
            </Form>
          </Card>
        </Col>
      </Row>
    </div>
  );
};

export default AddTOTP;
