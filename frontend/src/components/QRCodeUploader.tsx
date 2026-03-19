import React, { useState, useEffect, useCallback } from 'react';
import { Upload, Alert, Spin, Image, message } from 'antd';
import { InboxOutlined } from '@ant-design/icons';
import jsQR from 'jsqr';
import type { QRCodeData } from '@/types';

const { Dragger } = Upload;

interface QRCodeUploaderProps {
  onSuccess: (data: QRCodeData) => void;
  onError?: (error: string) => void;
}

const QRCodeUploader: React.FC<QRCodeUploaderProps> = ({ onSuccess, onError }) => {
  const [loading, setLoading] = useState(false);
  const [preview, setPreview] = useState<string | null>(null);

  const parseTOTPUrl = (url: string): QRCodeData => {
    const parsed = new URL(url);

    if (parsed.protocol !== 'otpauth:') {
      throw new Error('无效的TOTP二维码');
    }

    const pathParts = parsed.pathname.split(':');
    const account = decodeURIComponent(pathParts[pathParts.length - 1]);

    return {
      secret: parsed.searchParams.get('secret') || '',
      issuer: parsed.searchParams.get('issuer') || '',
      account,
      algorithm: parsed.searchParams.get('algorithm') || 'SHA1',
      digits: parseInt(parsed.searchParams.get('digits') || '6'),
      period: parseInt(parsed.searchParams.get('period') || '30'),
    };
  };

  // 粘贴事件处理
  const handlePaste = useCallback(async (e: ClipboardEvent) => {
    if (loading) return;

    const items = e.clipboardData?.items;
    if (!items) return;

    for (const item of Array.from(items)) {
      if (item.type.startsWith('image/')) {
        e.preventDefault();
        const file = item.getAsFile();
        if (file) {
          message.info('检测到粘贴的图片，正在解析...');
          handleParse(file);
        }
        break;
      }
    }
  }, [loading]);

  // 注册粘贴事件
  useEffect(() => {
    document.addEventListener('paste', handlePaste);
    return () => {
      document.removeEventListener('paste', handlePaste);
    };
  }, [handlePaste]);

  const handleParse = (file: File) => {
    setLoading(true);
    setPreview(null);

    const reader = new FileReader();
    reader.onload = (e) => {
      const result = e.target?.result as string;
      setPreview(result);

      const img = new window.Image();
      img.onload = () => {
        const canvas = document.createElement('canvas');
        const ctx = canvas.getContext('2d');
        if (!ctx) {
          setLoading(false);
          onError?.('无法创建画布');
          return;
        }

        canvas.width = img.width;
        canvas.height = img.height;
        ctx.drawImage(img, 0, 0);

        const imageData = ctx.getImageData(0, 0, canvas.width, canvas.height);
        const code = jsQR(imageData.data, canvas.width, canvas.height);

        if (code) {
          try {
            const data = parseTOTPUrl(code.data);
            if (!data.secret) {
              throw new Error('二维码中未找到密钥');
            }
            onSuccess(data);
          } catch (err: any) {
            onError?.(err.message || '解析失败');
          }
        } else {
          onError?.('无法识别二维码，请尝试手动输入');
        }
        setLoading(false);
      };
      img.onerror = () => {
        setLoading(false);
        onError?.('图片加载失败');
      };
      img.src = result;
    };
    reader.readAsDataURL(file);

    return false; // 阻止自动上传
  };

  return (
    <div>
      <Dragger
        accept="image/*"
        beforeUpload={handleParse}
        showUploadList={false}
        disabled={loading}
      >
        {preview ? (
          <div style={{ padding: 20 }}>
            <Image
              src={preview}
              alt="预览"
              style={{ maxHeight: 200, objectFit: 'contain' }}
              preview={false}
            />
            {loading && (
              <div style={{ marginTop: 16 }}>
                <Spin spinning={loading}>
                  <div style={{ padding: '8px 0' }}>
                    <span style={{ color: '#1890ff' }}>正在解析...</span>
                  </div>
                </Spin>
              </div>
            )}
          </div>
        ) : (
          <>
            <p className="ant-upload-drag-icon">
              <InboxOutlined />
            </p>
            <p className="ant-upload-text">点击、拖拽或 Ctrl+V 粘贴上传二维码</p>
            <p className="ant-upload-hint">支持 JPG, PNG, GIF 格式</p>
          </>
        )}
      </Dragger>
      <Alert
        message="图片将在本地解析，不会上传至服务器"
        type="info"
        showIcon
        style={{ marginTop: 16 }}
      />
    </div>
  );
};

export default QRCodeUploader;
