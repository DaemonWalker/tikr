import React, { useEffect, useState } from 'react';
import { Modal, Button, message, Alert, Typography, Spin } from 'antd';
import { DownloadOutlined, WarningOutlined } from '@ant-design/icons';
import { QRCodeSVG } from 'qrcode.react';
import { totpApi } from '@/api';

const { Text } = Typography;

interface QRCodeModalProps {
  open: boolean;
  onClose: () => void;
  itemId: number;
  itemName: string;
}

interface ExportData {
  secret: string;
  name: string;
  issuer?: string;
  algorithm: string;
  digits: number;
  period: number;
}

const QRCodeModal: React.FC<QRCodeModalProps> = ({ open, onClose, itemId, itemName }) => {
  const [loading, setLoading] = useState(false);
  const [exportData, setExportData] = useState<ExportData | null>(null);
  const [error, setError] = useState('');

  // 生成 otpauth:// URI
  const generateUri = (data: ExportData): string => {
    const label = data.issuer 
      ? `${encodeURIComponent(data.issuer)}:${encodeURIComponent(data.name)}`
      : encodeURIComponent(data.name);
    
    let uri = `otpauth://totp/${label}?secret=${data.secret}&algorithm=${data.algorithm}&digits=${data.digits}&period=${data.period}`;
    
    if (data.issuer) {
      uri += `&issuer=${encodeURIComponent(data.issuer)}`;
    }
    
    return uri;
  };

  // 加载导出数据
  useEffect(() => {
    if (open && itemId) {
      setLoading(true);
      setError('');
      totpApi.getExportData(itemId)
        .then((data) => {
          setExportData(data);
        })
        .catch(() => {
          setError('获取数据失败，请重试');
        })
        .finally(() => {
          setLoading(false);
        });
    }
  }, [open, itemId]);

  // 清理数据当关闭时
  useEffect(() => {
    if (!open) {
      setExportData(null);
      setError('');
    }
  }, [open]);

  // 下载二维码
  const handleDownload = () => {
    if (!exportData) return;
    
    const svg = document.querySelector('#qrcode-svg') as SVGElement;
    if (!svg) {
      message.error('找不到二维码');
      return;
    }

    // 创建 Canvas
    const canvas = document.createElement('canvas');
    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    const svgData = new XMLSerializer().serializeToString(svg);
    const img = new Image();
    
    img.onload = () => {
      canvas.width = 512;
      canvas.height = 512;
      ctx.fillStyle = 'white';
      ctx.fillRect(0, 0, canvas.width, canvas.height);
      ctx.drawImage(img, 0, 0, 512, 512);
      
      const link = document.createElement('a');
      link.download = `totp-${itemName}.png`;
      link.href = canvas.toDataURL('image/png');
      document.body.appendChild(link);
      link.click();
      document.body.removeChild(link);
      message.success('下载成功');
    };
    
    img.src = 'data:image/svg+xml;base64,' + btoa(unescape(encodeURIComponent(svgData)));
  };

  const uri = exportData ? generateUri(exportData) : '';

  return (
    <Modal
      title="导出TOTP二维码"
      open={open}
      onCancel={onClose}
      footer={[
        <Button key="download" icon={<DownloadOutlined />} onClick={handleDownload} disabled={!exportData || !!error}>
          下载二维码
        </Button>,
        <Button key="close" type="primary" onClick={onClose}>
          关闭
        </Button>,
      ]}
      centered
      width={400}
    >
      <div style={{ padding: '12px 0' }}>
        {/* 安全警告 */}
        <Alert
          type="warning"
          showIcon
          icon={<WarningOutlined />}
          message="安全提示"
          description={
            <>
              <Text type="warning">
                • 此二维码包含完整的密钥信息
              </Text>
              <br />
              <Text type="warning">
                • 请妥善保管，不要分享给他人
              </Text>
              <br />
              <Text type="warning">
                • 此操作已被记录到系统日志
              </Text>
            </>
          }
          style={{ marginBottom: 20 }}
        />

        {/* 加载状态 */}
        {loading && (
          <div style={{ textAlign: 'center', padding: 40 }}>
            <Spin size="large" />
            <p style={{ marginTop: 16, color: '#999' }}>加载中...</p>
          </div>
        )}

        {/* 错误状态 */}
        {error && !loading && (
          <div style={{ textAlign: 'center', padding: 40, color: '#ff4d4f' }}>
            {error}
          </div>
        )}

        {/* 二维码 */}
        {!loading && !error && exportData && (
          <div style={{ textAlign: 'center' }}>
            <div style={{ 
              display: 'inline-block', 
              padding: 16, 
              background: 'white', 
              borderRadius: 8,
              border: '1px solid #f0f0f0'
            }}>
              <QRCodeSVG
                id="qrcode-svg"
                value={uri}
                size={256}
                level="M"
                includeMargin={false}
              />
            </div>
            <p style={{ marginTop: 16, color: '#666', fontSize: 14 }}>
              使用 Google Authenticator、Microsoft Authenticator 等应用扫描
            </p>
          </div>
        )}
      </div>
    </Modal>
  );
};

export default QRCodeModal;
