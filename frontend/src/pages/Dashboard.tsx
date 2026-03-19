import React, { useEffect, useState, useCallback } from 'react';
import { Row, Col, Input, Button, Empty, Typography } from 'antd';
import { PlusOutlined, SearchOutlined } from '@ant-design/icons';
import { Link } from 'react-router-dom';
import { useTOTPStore } from '@/store';
import { useDebounce } from '@/hooks';
import { TOTPCodeCard, GlobalCountdown } from '@/components';

const { Title } = Typography;

const Dashboard: React.FC = () => {
  const { items, fetchItems, isLoading } = useTOTPStore();
  const [searchKeyword, setSearchKeyword] = useState('');
  const debouncedKeyword = useDebounce(searchKeyword, 300);

  useEffect(() => {
    fetchItems();
  }, []);

  // 全局刷新回调
  const handleGlobalRefresh = useCallback(() => {
    // 触发页面刷新，让各个卡片重新获取验证码
    window.dispatchEvent(new CustomEvent('totp-refresh'));
  }, []);

  // 筛选和排序
  const filteredItems = items
    .filter((item) => {
      if (!debouncedKeyword) return true;
      const keyword = debouncedKeyword.toLowerCase();
      return (
        item.name.toLowerCase().includes(keyword) ||
        (item.description?.toLowerCase().includes(keyword) ?? false) ||
        (item.issuer?.toLowerCase().includes(keyword) ?? false)
      );
    })
    .sort((a, b) => {
      // 收藏置顶
      if (a.is_favorite !== b.is_favorite) {
        return a.is_favorite ? -1 : 1;
      }
      // 按排序值
      if (a.sort_order !== b.sort_order) {
        return a.sort_order - b.sort_order;
      }
      // 按创建时间倒序
      return new Date(b.created_at).getTime() - new Date(a.created_at).getTime();
    });

  return (
    <div>
      {/* 头部 */}
      <div
        style={{
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          marginBottom: 24,
        }}
      >
        <Title level={4} style={{ margin: 0 }}>
          我的TOTP码
        </Title>
        <Link to="/add">
          <Button type="primary" icon={<PlusOutlined />}>
            添加TOTP
          </Button>
        </Link>
      </div>

      {/* 搜索 */}
      <Input
        placeholder="搜索名称、备注或服务商"
        prefix={<SearchOutlined />}
        value={searchKeyword}
        onChange={(e) => setSearchKeyword(e.target.value)}
        style={{ marginBottom: 24, maxWidth: 400 }}
        allowClear
      />

      {/* 列表 */}
      {filteredItems.length > 0 ? (
        <Row gutter={[16, 16]} style={{ paddingBottom: 80 }}>
          {filteredItems.map((item) => (
            <Col key={item.id} xs={24} sm={12} lg={8} xl={6}>
              <TOTPCodeCard item={item} />
            </Col>
          ))}
        </Row>
      ) : (
        <Empty
          description={
            items.length === 0
              ? '还没有TOTP码，点击右上角添加'
              : '没有找到匹配的TOTP码'
          }
          style={{ marginTop: 100 }}
        />
      )}

      {/* 全局倒计时 */}
      <GlobalCountdown period={30} onRefresh={handleGlobalRefresh} />
    </div>
  );
};

export default Dashboard;
