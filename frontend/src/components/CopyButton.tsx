import React from 'react';
import { Button, Tooltip } from 'antd';
import { CopyOutlined, CheckOutlined } from '@ant-design/icons';
import { useCopy } from '@/hooks';

interface CopyButtonProps {
  text: string;
  size?: 'small' | 'middle' | 'large';
  showText?: boolean;
}

const CopyButton: React.FC<CopyButtonProps> = ({
  text,
  size = 'middle',
  showText = false,
}) => {
  const { copy, copied } = useCopy();

  return (
    <Tooltip title={copied ? '已复制' : '复制'}>
      <Button
        type="text"
        size={size}
        icon={copied ? <CheckOutlined style={{ color: '#52c41a' }} /> : <CopyOutlined />}
        onClick={() => copy(text)}
      >
        {showText && (copied ? '已复制' : '复制')}
      </Button>
    </Tooltip>
  );
};

export default CopyButton;
