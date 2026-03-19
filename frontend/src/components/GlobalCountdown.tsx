import React, { useState, useEffect } from 'react';

interface GlobalCountdownProps {
  period?: number;
  onRefresh?: () => void;
}

const GlobalCountdown: React.FC<GlobalCountdownProps> = ({ 
  period = 30, 
  onRefresh 
}) => {
  const [remaining, setRemaining] = useState(period);

  useEffect(() => {
    const calculateRemaining = () => {
      const now = Math.floor(Date.now() / 1000);
      const elapsed = now % period;
      return period - elapsed;
    };

    setRemaining(calculateRemaining());

    const timer = setInterval(() => {
      const newRemaining = calculateRemaining();
      setRemaining(newRemaining);
      
      if (newRemaining === period || newRemaining <= 0) {
        onRefresh?.();
      }
    }, 1000);

    return () => clearInterval(timer);
  }, [period, onRefresh]);

  const progress = (remaining / period) * 100;

  const getColor = () => {
    if (remaining > period * 0.33) return '#1677ff';
    if (remaining > period * 0.17) return '#faad14';
    return '#f5222d';
  };

  return (
    <div
      style={{
        position: 'fixed',
        bottom: 0,
        left: 0,
        right: 0,
        background: '#fff',
        borderTop: '1px solid #f0f0f0',
        padding: '12px 24px',
        display: 'flex',
        alignItems: 'center',
        gap: 16,
        zIndex: 100,
        boxShadow: '0 -2px 8px rgba(0,0,0,0.05)',
      }}
    >
      <span style={{ 
        fontSize: 14, 
        color: '#666', 
        whiteSpace: 'nowrap',
        minWidth: 180
      }}>
        验证码将在 {remaining} 秒后刷新
      </span>
      
      <div
        style={{
          flex: 1,
          height: 4,
          background: '#f0f0f0',
          borderRadius: 2,
          overflow: 'hidden',
        }}
      >
        <div
          style={{
            width: `${progress}%`,
            height: '100%',
            background: getColor(),
            borderRadius: 2,
            transition: 'width 0.3s linear, background 0.3s ease',
          }}
        />
      </div>
    </div>
  );
};

export default GlobalCountdown;
