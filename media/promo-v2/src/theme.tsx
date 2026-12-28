import React from 'react';
import { AbsoluteFill, Easing, Img, staticFile } from 'remotion';

export const COLORS = {
  deep0: '#041819',
  deep1: '#061d1e',
  deep2: '#082728',
  deep3: '#0d3535',
  deep4: '#123f3e',
  ink: '#123b3a',
  ink2: '#1b4643',
  ink3: '#2a5d58',
  muted: '#587b76',
  muted2: '#7b9a95',
  mutedDark: '#b8d5cf',
  paper: '#f7fbfa',
  paper2: '#edf6f3',
  paper3: '#e1efeb',
  white: '#ffffff',
  teal: '#168372',
  tealDeep: '#0f6c61',
  tealBright: '#22a991',
  mint: '#63d8c4',
  mintSoft: '#9be8db',
  orange: '#e47f32',
  amber: '#f3a446',
  gold: '#f7c43b',
  goldDeep: '#b36a13',
  red: '#cf5847',
  borderLight: 'rgba(20,77,71,0.13)',
  borderDark: 'rgba(181,229,220,0.18)',
} as const;

export const FONT_CN =
  '"Microsoft YaHei UI", "Microsoft YaHei", "PingFang SC", "Noto Sans SC", sans-serif';
export const FONT_NUM = 'Bahnschrift, "DIN Alternate", "Arial Narrow", sans-serif';
export const FONT_MONO = 'Bahnschrift, "Cascadia Mono", Consolas, monospace';

export const CLAMP = {
  extrapolateLeft: 'clamp',
  extrapolateRight: 'clamp',
} as const;

export const EASE = {
  linear: Easing.linear,
  out: Easing.out(Easing.cubic),
  outStrong: Easing.bezier(0.16, 1, 0.3, 1),
  smooth: Easing.bezier(0.45, 0, 0.2, 1),
  swift: Easing.bezier(0.3, 0, 0.2, 1),
  snap: Easing.bezier(0.2, 1.25, 0.3, 1),
  fly: Easing.bezier(0.34, 1.4, 0.44, 1),
  land: Easing.bezier(0.2, 0.75, 0.3, 1),
  slide: Easing.bezier(0.45, 0, 0.18, 1),
  exit: Easing.in(Easing.cubic),
  softBack: Easing.bezier(0.3, 1.18, 0.5, 1),
};

export const clamp01 = (value: number) => (value < 0 ? 0 : value > 1 ? 1 : value);

export const lerp = (from: number, to: number, progress: number) =>
  from + (to - from) * progress;

export const ramp = (
  frame: number,
  start: number,
  duration: number,
  easing: (input: number) => number = EASE.out,
) => {
  if (duration <= 0) return frame >= start ? 1 : 0;
  return easing(clamp01((frame - start) / duration));
};

export const seg = (
  value: number,
  start: number,
  end: number,
  easing: (input: number) => number = (input) => input,
) => {
  if (end <= start) return value >= end ? 1 : 0;
  return easing(clamp01((value - start) / (end - start)));
};

export const hexToRgb = (hex: string): [number, number, number] => {
  if (hex.startsWith('rgb')) {
    const parts = hex.match(/[\d.]+/g)?.map(Number) ?? [0, 0, 0];
    return [parts[0] ?? 0, parts[1] ?? 0, parts[2] ?? 0];
  }
  const clean = hex.replace('#', '');
  return [
    Number.parseInt(clean.slice(0, 2), 16),
    Number.parseInt(clean.slice(2, 4), 16),
    Number.parseInt(clean.slice(4, 6), 16),
  ];
};

export const alpha = (hex: string, opacity: number) => {
  const [r, g, b] = hexToRgb(hex);
  return `rgba(${r},${g},${b},${clamp01(opacity).toFixed(4)})`;
};

export const mixHex = (a: string, b: string, progress: number) => {
  const q = clamp01(progress);
  const aa = hexToRgb(a);
  const bb = hexToRgb(b);
  return `rgb(${Math.round(lerp(aa[0], bb[0], q))},${Math.round(
    lerp(aa[1], bb[1], q),
  )},${Math.round(lerp(aa[2], bb[2], q))})`;
};

export const softShadow = (elevation: number, opacity = 0.24) =>
  `0 ${Math.round(8 + elevation * 1.25)}px ${Math.round(20 + elevation * 2.5)}px rgba(2,20,20,${(
    opacity *
    (0.66 + elevation / 100)
  ).toFixed(3)}), 0 2px 7px rgba(2,20,20,${(opacity * 0.36).toFixed(3)})`;

export const seeded = (index: number, salt = 1) => {
  const x = Math.sin(index * 127.1 + salt * 311.7) * 43758.5453123;
  return x - Math.floor(x);
};

export const DogMark: React.FC<{ size?: number; style?: React.CSSProperties }> = ({
  size = 48,
  style,
}) => (
  <Img
    src={staticFile('textures/live/brand-logo.svg')}
    style={{ width: size, height: size, display: 'block', objectFit: 'contain', ...style }}
  />
);

export const BrandLockup: React.FC<{
  tone?: 'dark' | 'light';
  label?: string;
  left?: number;
  top?: number;
  opacity?: number;
}> = ({ tone = 'dark', label = '智慧供应链', left = 82, top = 54, opacity = 1 }) => {
  const ink = tone === 'dark' ? COLORS.white : COLORS.ink;
  return (
    <div
      style={{
        position: 'absolute',
        left,
        top,
        display: 'flex',
        alignItems: 'center',
        gap: 16,
        opacity,
        fontFamily: FONT_CN,
        zIndex: 20,
      }}
    >
      <div
        style={{
          width: 62,
          height: 62,
          borderRadius: 18,
          display: 'grid',
          placeItems: 'center',
          background: 'linear-gradient(145deg, #ffd657, #f2ae23)',
          boxShadow:
            '0 12px 28px rgba(0,10,11,0.28), inset 0 2px 0 rgba(255,255,255,0.55)',
        }}
      >
        <DogMark size={48} />
      </div>
      <div
        style={{
          fontSize: 29,
          lineHeight: 1,
          fontWeight: 780,
          letterSpacing: '0.08em',
          color: ink,
          whiteSpace: 'nowrap',
        }}
      >
        {label}
      </div>
    </div>
  );
};

export const TopMeta: React.FC<{
  children: React.ReactNode;
  tone?: 'dark' | 'light';
  opacity?: number;
}> = ({ children, tone = 'dark', opacity = 1 }) => (
  <div
    style={{
      position: 'absolute',
      right: 84,
      top: 68,
      fontFamily: FONT_NUM,
      fontSize: 23,
      lineHeight: 1,
      fontWeight: 600,
      letterSpacing: '0.23em',
      color: tone === 'dark' ? 'rgba(195,231,224,0.66)' : 'rgba(37,91,86,0.58)',
      opacity,
      whiteSpace: 'nowrap',
      zIndex: 20,
    }}
  >
    {children}
  </div>
);

export const DotGrid: React.FC<{
  color: string;
  size?: number;
  opacity?: number;
  mask?: string;
}> = ({
  color,
  size = 42,
  opacity = 0.3,
  mask = 'radial-gradient(ellipse 82% 78% at 50% 50%, #000 18%, transparent 92%)',
}) => (
  <AbsoluteFill
    style={{
      opacity,
      backgroundImage: `radial-gradient(${color} 1.35px, transparent 1.6px)`,
      backgroundSize: `${size}px ${size}px`,
      WebkitMaskImage: mask,
      maskImage: mask,
      pointerEvents: 'none',
    }}
  />
);

export const LineGrid: React.FC<{
  color: string;
  size?: number;
  opacity?: number;
}> = ({ color, size = 64, opacity = 0.2 }) => (
  <AbsoluteFill
    style={{
      opacity,
      backgroundImage: `linear-gradient(${color} 1px, transparent 1px), linear-gradient(90deg, ${color} 1px, transparent 1px)`,
      backgroundSize: `${size}px ${size}px`,
      WebkitMaskImage:
        'radial-gradient(ellipse 84% 80% at 52% 50%, #000 20%, transparent 94%)',
      maskImage: 'radial-gradient(ellipse 84% 80% at 52% 50%, #000 20%, transparent 94%)',
      pointerEvents: 'none',
    }}
  />
);

export const Vignette: React.FC<{ strength?: number; color?: string }> = ({
  strength = 0.46,
  color = 'rgba(0,12,13,1)',
}) => (
  <AbsoluteFill
    style={{
      pointerEvents: 'none',
      boxShadow: `inset 0 0 160px ${color}`,
      opacity: strength,
    }}
  />
);

export const DarkStage: React.FC<{
  children?: React.ReactNode;
  brightAt?: { x: number; y: number };
  warmAt?: { x: number; y: number };
}> = ({ children, brightAt = { x: 67, y: 43 }, warmAt = { x: 10, y: 96 } }) => (
  <AbsoluteFill
    style={{
      overflow: 'hidden',
      background: [
        `radial-gradient(820px 660px at ${brightAt.x}% ${brightAt.y}%, rgba(34,169,145,0.24), transparent 71%)`,
        `radial-gradient(640px 520px at ${warmAt.x}% ${warmAt.y}%, rgba(247,196,59,0.105), transparent 74%)`,
        'linear-gradient(145deg, #0d3535 0%, #082728 56%, #061d1e 100%)',
      ].join(','),
      color: COLORS.white,
      fontFamily: FONT_CN,
    }}
  >
    <LineGrid color="rgba(176,226,216,0.24)" size={68} opacity={0.2} />
    {children}
    <Vignette strength={0.64} />
  </AbsoluteFill>
);

export const LightStage: React.FC<{
  children?: React.ReactNode;
  glowAt?: { x: number; y: number };
  warmAt?: { x: number; y: number };
}> = ({ children, glowAt = { x: 84, y: 14 }, warmAt = { x: 8, y: 92 } }) => (
  <AbsoluteFill
    style={{
      overflow: 'hidden',
      background: [
        `radial-gradient(760px 560px at ${glowAt.x}% ${glowAt.y}%, rgba(43,190,167,0.16), transparent 72%)`,
        `radial-gradient(680px 500px at ${warmAt.x}% ${warmAt.y}%, rgba(242,160,62,0.11), transparent 74%)`,
        'linear-gradient(145deg, #f8fcfb 0%, #edf6f3 100%)',
      ].join(','),
      color: COLORS.ink,
      fontFamily: FONT_CN,
    }}
  >
    <DotGrid color="rgba(28,111,100,0.22)" size={38} opacity={0.8} />
    {children}
  </AbsoluteFill>
);
