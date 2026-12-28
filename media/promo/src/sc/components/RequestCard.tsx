import React from 'react';
import { C, FONT_CN, FONT_NUM, alpha } from '../theme';

export const REQUEST_DEFAULTS = {
  location: '华东仓 · 采购申请',
  requestNo: 'REQ · 016',
  itemTitle: '16 台手持式条码扫描器',
  quantityLabel: '采购数量',
  quantityValue: '16 台',
  budgetLabel: '预算金额',
  budgetValue: '¥ 12,800',
  tag: '仓储设备补充 · 采购申请待追踪',
  ink: C.ink,
  accent: C.teal,
  highlight: C.goldDeep,
};

export type RequestCardProps = typeof REQUEST_DEFAULTS;

export const RequestCard: React.FC<Partial<RequestCardProps> & {
  style?: React.CSSProperties;
}> = ({
  location = REQUEST_DEFAULTS.location,
  itemTitle = REQUEST_DEFAULTS.itemTitle,
  quantityLabel = REQUEST_DEFAULTS.quantityLabel,
  quantityValue = REQUEST_DEFAULTS.quantityValue,
  budgetLabel = REQUEST_DEFAULTS.budgetLabel,
  budgetValue = REQUEST_DEFAULTS.budgetValue,
  tag = REQUEST_DEFAULTS.tag,
  ink = REQUEST_DEFAULTS.ink,
  accent = REQUEST_DEFAULTS.accent,
  highlight = REQUEST_DEFAULTS.highlight,
  style,
}) => {
  return (
    <div
      style={{
        width: 1120,
        height: 520,
        boxSizing: 'border-box',
        borderRadius: 34,
        padding: '48px 54px',
        position: 'relative',
        overflow: 'hidden',
        color: ink,
        fontFamily: FONT_CN,
        background: 'linear-gradient(155deg, rgba(250,255,253,0.985), rgba(233,246,242,0.97))',
        border: '2px solid rgba(255,255,255,0.86)',
        boxShadow:
          '0 32px 110px rgba(0,10,12,0.46), 0 0 0 1px rgba(64,156,139,0.14), inset 0 2px 0 #fff',
        ...style,
      }}
    >
      <div
        style={{
          position: 'absolute',
          inset: 0,
          background: 'linear-gradient(120deg, rgba(255,255,255,0.45), rgba(255,255,255,0) 42%)',
          pointerEvents: 'none',
        }}
      />
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          gap: 16,
          color: accent,
          fontSize: 32,
          lineHeight: 1.2,
          fontWeight: 800,
          letterSpacing: '0.06em',
        }}
      >
        <span
          style={{
            width: 13,
            height: 13,
            borderRadius: '50%',
            background: C.amber,
            boxShadow: `0 0 0 8px ${alpha(C.amber, 0.14)}`,
            flex: 'none',
          }}
        />
        {location}
      </div>

      <div
        style={{
          marginTop: 24,
          fontSize: 68,
          lineHeight: 1.15,
          fontWeight: 850,
          letterSpacing: '-0.025em',
          whiteSpace: 'nowrap',
          color: ink,
        }}
      >
        {itemTitle}
      </div>

      <div
        style={{
          marginTop: 32,
          display: 'grid',
          gridTemplateColumns: '1.15fr 0.85fr',
          gap: 28,
        }}
      >
        <div
          style={{
            height: 132,
            borderRadius: 22,
            padding: '14px 28px',
            boxSizing: 'border-box',
            background: '#fff',
            border: '1.5px solid #d8e8e3',
            boxShadow: '0 12px 28px rgba(18,74,67,0.07)',
          }}
        >
          <div style={{ fontSize: 32, lineHeight: 1.2, color: '#6a817e', letterSpacing: '0.04em' }}>
            {quantityLabel}
          </div>
          <div
            style={{
              marginTop: 8,
              fontFamily: FONT_NUM,
              fontSize: 48,
              lineHeight: 1,
              fontWeight: 700,
              color: '#153e39',
              whiteSpace: 'nowrap',
            }}
          >
            {quantityValue}
          </div>
        </div>

        <div
          style={{
            height: 132,
            borderRadius: 22,
            padding: '14px 28px',
            boxSizing: 'border-box',
            background: '#fff',
            border: '1.5px solid #d8e8e3',
            boxShadow: '0 12px 28px rgba(18,74,67,0.07)',
          }}
        >
          <div style={{ fontSize: 32, lineHeight: 1.2, color: '#6a817e', letterSpacing: '0.04em' }}>
            {budgetLabel}
          </div>
          <div
            style={{
              marginTop: 8,
              fontFamily: FONT_NUM,
              fontSize: 48,
              lineHeight: 1,
              fontWeight: 700,
              color: highlight,
              whiteSpace: 'nowrap',
            }}
          >
            {budgetValue}
          </div>
        </div>
      </div>

      <div
        style={{
          display: 'inline-flex',
          alignItems: 'center',
          gap: 12,
          marginTop: 24,
          padding: '8px 18px',
          borderRadius: 999,
          background: '#e6f4f0',
          color: '#126d62',
          fontSize: 32,
          lineHeight: 1.2,
          fontWeight: 700,
          whiteSpace: 'nowrap',
        }}
      >
        <span style={{ width: 10, height: 10, borderRadius: '50%', background: C.tealBright }} />
        {tag}
      </div>
    </div>
  );
};
