import React, { useState } from 'react';
import { Card, Space, Typography, Dropdown, Button, Popconfirm } from 'antd';

const { Text, Title } = Typography;
import {
  StarOutlined,
  StarFilled,
  EditOutlined,
  DeleteOutlined,
  MoreOutlined,
  QrcodeOutlined,
} from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { useTOTPRefresh } from '@/hooks';
import { useTOTPStore } from '@/store';
import { generateTOTPColor } from '@/utils/color';
import CopyButton from './CopyButton';
import QRCodeModal from './QRCodeModal';
import type { TOTPItem } from '@/types';

interface TOTPCodeCardProps {
  item: TOTPItem;
}

const TOTPCodeCard: React.FC<TOTPCodeCardProps> = ({ item }) => {
  const navigate = useNavigate();
  const { toggleFavorite, deleteItem } = useTOTPStore();
  const { code } = useTOTPRefresh({ id: item.id });
  const [qrModalOpen, setQrModalOpen] = useState(false);
  
  // 根据 item 信息生成动态颜色
  const colors = generateTOTPColor(item);

  const handleFavorite = async () => {
    await toggleFavorite(item.id);
  };

  const handleDelete = async () => {
    await deleteItem(item.id);
  };

  const dropdownItems = [
    {
      key: 'qrcode',
      icon: <QrcodeOutlined />,
      label: '导出二维码',
      onClick: () => setQrModalOpen(true),
    },
    {
      key: 'edit',
      icon: <EditOutlined />,
      label: '编辑',
      onClick: () => navigate(`/edit/${item.id}`),
    },
    {
      key: 'delete',
      icon: <DeleteOutlined />,
      label: (
        <Popconfirm
          title="确定要删除吗？"
          description={`删除后无法恢复，请确认是否删除 "${item.name}"`}
          onConfirm={handleDelete}
          okText="删除"
          cancelText="取消"
          okButtonProps={{ danger: true }}
        >
          <span style={{ color: '#ff4d4f' }}>删除</span>
        </Popconfirm>
      ),
    },
  ];

  return (
    <Card
      hoverable
      style={{ position: 'relative' }}
      styles={{ body: { padding: 20 } }}
    >
      {/* 头部 */}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: 16 }}>
        <Space style={{ flex: 1, minWidth: 0 }}>
          <Button
            type="text"
            icon={item.is_favorite ? <StarFilled style={{ color: '#faad14' }} /> : <StarOutlined />}
            onClick={handleFavorite}
          />
          <div>
            <Title
              level={5}
              style={{ margin: 0, fontSize: 16, lineHeight: '24px', wordBreak: 'break-all' }}
            >
              {item.name}
            </Title>
            {item.issuer && (
              <Text
                type="secondary"
                style={{ fontSize: 12, lineHeight: '20px', wordBreak: 'break-all' }}
              >
                {item.issuer}
              </Text>
            )}
          </div>
        </Space>
        <Dropdown menu={{ items: dropdownItems }} placement="bottomRight">
          <Button type="text" icon={<MoreOutlined />} />
        </Dropdown>
      </div>

      {/* TOTP码 */}
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          background: colors.background,
          padding: '16px 20px',
          borderRadius: 8,
          marginBottom: 12,
        }}
      >
        <Text
          style={{
            fontSize: 32,
            fontFamily: 'Roboto Mono, monospace',
            fontWeight: 600,
            letterSpacing: 4,
            color: colors.primary,
          }}
        >
          {code}
        </Text>
        <CopyButton text={code} size="large" />
      </div>

      {/* 底部 */}
      <Text type="secondary" ellipsis style={{ maxWidth: '100%' }}>
        {item.description || '暂无备注'}
      </Text>

      {/* 二维码弹窗 */}
      <QRCodeModal
        open={qrModalOpen}
        onClose={() => setQrModalOpen(false)}
        itemId={item.id}
        itemName={item.name}
      />
    </Card>
  );
};

export default TOTPCodeCard;
