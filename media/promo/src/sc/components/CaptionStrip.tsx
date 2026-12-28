import React from 'react';
import { AbsoluteFill, useCurrentFrame } from 'remotion';
import { C, FONT_CN, easeInOut, easeOut, ramp, range } from '../theme';

export const CAPTION_DEFAULTS = {
  text: '',
  bottom: 22,
  fontSize: 60,
  tone: 'dark' as 'dark' | 'light',
  duration: 60,
};

export type CaptionStripProps = typeof CAPTION_DEFAULTS;

export const CaptionStrip: React.FC<Partial<CaptionStripProps>> = ({
  text = CAPTION_DEFAULTS.text,
  bottom = CAPTION_DEFAULTS.bottom,
  fontSize = CAPTION_DEFAULTS.fontSize,
  tone = CAPTION_DEFAULTS.tone,
  duration = CAPTION_DEFAULTS.duration,
}) => {
  const frame = useCurrentFrame();
  if (!text) return null;

  const fadeIn = ramp(frame, 0, 4, easeOut);
  const fadeOut = 1 - range(frame, Math.max(1, duration - 5), duration, easeInOut);
  const opacity = Math.min(fadeIn, fadeOut);
  const isDark = tone === 'dark';
  const accent = isDark ? C.gold : C.teal;
  // 32 字长句在 60px 下会超过 1920 安全宽度；长句自动落到 56px 档，仍高于 1080 可读线。
  const renderFontSize = text.length >= 30 ? Math.min(fontSize, 56) : fontSize;

  return (
    <AbsoluteFill
      style={{
        justifyContent: 'flex-end',
        alignItems: 'center',
        paddingBottom: bottom,
        pointerEvents: 'none',
        fontFamily: FONT_CN,
      }}
    >
      <div
        style={{
          maxWidth: 1880,
          boxSizing: 'border-box',
          display: 'flex',
          alignItems: 'center',
          gap: 14,
          padding: '11px 20px 13px 18px',
          borderRadius: 18,
          background: isDark ? 'rgba(4,24,25,0.87)' : 'rgba(255,255,255,0.94)',
          border: isDark
            ? '1px solid rgba(229,244,240,0.17)'
            : '1px solid rgba(22,53,54,0.16)',
          boxShadow: isDark
            ? '0 16px 42px rgba(0,10,11,0.35), inset 0 1px 0 rgba(255,255,255,0.06)'
            : '0 16px 42px rgba(24,68,61,0.15), inset 0 1px 0 rgba(255,255,255,0.9)',
          opacity,
          transform: `translateY(${((1 - fadeIn) * 10).toFixed(2)}px)`,
        }}
      >
        <span
          style={{
            width: 6,
            height: Math.round(renderFontSize * 0.74),
            borderRadius: 999,
            background: accent,
            opacity: 0.95,
            flex: 'none',
          }}
        />
        <span
          style={{
            color: isDark ? '#f8fbfa' : C.ink,
            fontSize: renderFontSize,
            lineHeight: 1.22,
            fontWeight: 650,
            letterSpacing: '0.012em',
            whiteSpace: 'pre',
            textShadow: isDark ? '0 1px 2px rgba(0,0,0,0.25)' : undefined,
          }}
        >
          {text}
        </span>
      </div>
    </AbsoluteFill>
  );
};
