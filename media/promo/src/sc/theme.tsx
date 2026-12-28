import React from 'react';
import { AbsoluteFill, Easing, Img, staticFile } from 'remotion';

export const C = {
  deep: '#071f20',
  stage: '#0b2d2e',
  stage2: '#123f3e',
  sidebar: '#163536',
  teal: '#13786b',
  tealBright: '#168372',
  mint: '#e8f7f3',
  mintBg: '#f1f6f4',
  pageBg: '#f4f7f8',
  white: '#ffffff',
  ink: '#163536',
  ink2: '#24443f',
  muted: '#5f7975',
  line: '#d8e7e2',
  orange: '#e47f32',
  orangeSoft: '#fff2e6',
  amber: '#ee984b',
  gold: '#f7c43b',
  goldDeep: '#b36a13',
  red: '#c95345',
} as const;

export const FONT_CN =
  '"Microsoft YaHei UI", "Microsoft YaHei", "Noto Sans SC", "PingFang SC", sans-serif';
export const FONT_NUM = 'Bahnschrift, "DIN Alternate", "Microsoft YaHei", sans-serif';

export const CLAMP = {
  extrapolateLeft: 'clamp',
  extrapolateRight: 'clamp',
} as const;

export const easeSoft = Easing.bezier(0.35, 0, 0.2, 1);
export const easeSoftBack = Easing.bezier(0.3, 1.18, 0.5, 1);
export const easeSnap = Easing.bezier(0.3, 1, 0.35, 1);
export const easeOut = Easing.out(Easing.cubic);
export const easeInOut = Easing.inOut(Easing.cubic);

export const clamp01 = (n: number) => Math.max(0, Math.min(1, n));
export const lerp = (a: number, b: number, t: number) => a + (b - a) * t;

export const ramp = (
  frame: number,
  start: number,
  duration: number,
  easing: (t: number) => number = easeOut,
) => {
  if (duration <= 0) return frame >= start ? 1 : 0;
  const raw = clamp01((frame - start) / duration);
  return easing(raw);
};

export const range = (
  frame: number,
  from: number,
  to: number,
  easing: (t: number) => number = easeInOut,
) => {
  if (from === to) return frame >= to ? 1 : 0;
  return easing(clamp01((frame - from) / (to - from)));
};

const hexToRgb = (color: string): [number, number, number] => {
  // mixHex 的输出是 rgb(...)，允许继续参与二次混色（状态卡需要多段颜色插值）。
  if (color.startsWith('rgb')) {
    const parts = color.match(/[\d.]+/g)?.map(Number) ?? [0, 0, 0];
    return [parts[0] ?? 0, parts[1] ?? 0, parts[2] ?? 0];
  }
  const clean = color.replace('#', '');
  return [
    parseInt(clean.slice(0, 2), 16),
    parseInt(clean.slice(2, 4), 16),
    parseInt(clean.slice(4, 6), 16),
  ];
};

export const mixHex = (a: string, b: string, t: number) => {
  const q = clamp01(t);
  const aa = hexToRgb(a);
  const bb = hexToRgb(b);
  return `rgb(${Math.round(lerp(aa[0], bb[0], q))},${Math.round(lerp(aa[1], bb[1], q))},${Math.round(lerp(aa[2], bb[2], q))})`;
};

export const alpha = (hex: string, opacity: number) => {
  const [r, g, b] = hexToRgb(hex);
  return `rgba(${r},${g},${b},${clamp01(opacity).toFixed(4)})`;
};

export const DogLogo: React.FC<{ size?: number; style?: React.CSSProperties }> = ({
  size = 80,
  style,
}) => (
  <Img
    src={staticFile('textures/live/brand-logo.svg')}
    style={{ width: size, height: size, display: 'block', objectFit: 'contain', ...style }}
  />
);

export const StageBackdrop: React.FC<{
  children?: React.ReactNode;
  warm?: boolean;
  brightAt?: { x: number; y: number };
}> = ({ children, warm = true, brightAt = { x: 72, y: 42 } }) => (
  <AbsoluteFill
    style={{
      overflow: 'hidden',
      background: C.deep,
      color: C.white,
      fontFamily: FONT_CN,
    }}
  >
    <AbsoluteFill
      style={{
        background: [
          `radial-gradient(920px 680px at ${brightAt.x}% ${brightAt.y}%, rgba(38,190,166,0.22), transparent 68%)`,
          warm
            ? 'radial-gradient(650px 520px at 88% 76%, rgba(247,196,59,0.105), transparent 72%)'
            : 'radial-gradient(620px 480px at 14% 78%, rgba(247,196,59,0.06), transparent 72%)',
          'linear-gradient(145deg, #0d3535 0%, #092829 55%, #071f20 100%)',
        ].join(','),
      }}
    />
    <AbsoluteFill
      style={{
        opacity: 0.24,
        backgroundImage: 'radial-gradient(rgba(190,226,217,0.38) 1.15px, transparent 1.35px)',
        backgroundSize: '44px 44px',
        WebkitMaskImage: 'radial-gradient(ellipse 82% 78% at 54% 50%, #000 16%, transparent 88%)',
        maskImage: 'radial-gradient(ellipse 82% 78% at 54% 50%, #000 16%, transparent 88%)',
      }}
    />
    {children}
  </AbsoluteFill>
);

export const LightBackdrop: React.FC<{ children?: React.ReactNode }> = ({ children }) => (
  <AbsoluteFill
    style={{
      overflow: 'hidden',
      background: C.mintBg,
      color: C.ink,
      fontFamily: FONT_CN,
    }}
  >
    <AbsoluteFill
      style={{
        background: [
          'radial-gradient(760px 500px at 7% 10%, rgba(38,172,149,0.12), transparent 72%)',
          'radial-gradient(760px 580px at 96% 93%, rgba(247,196,59,0.12), transparent 70%)',
        ].join(','),
      }}
    />
    <AbsoluteFill
      style={{
        opacity: 0.5,
        backgroundImage:
          'linear-gradient(#dbe8e4 1px, transparent 1px), linear-gradient(90deg, #dbe8e4 1px, transparent 1px)',
        backgroundSize: '64px 64px',
        WebkitMaskImage: 'linear-gradient(180deg, #000, transparent 84%)',
        maskImage: 'linear-gradient(180deg, #000, transparent 84%)',
      }}
    />
    {children}
  </AbsoluteFill>
);
