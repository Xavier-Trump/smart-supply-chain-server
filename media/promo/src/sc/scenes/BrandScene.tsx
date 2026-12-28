import React from 'react';
import { AbsoluteFill, useCurrentFrame } from 'remotion';
import {
  C,
  DogLogo,
  FONT_CN,
  StageBackdrop,
  alpha,
  clamp01,
  easeInOut,
  easeOut,
  easeSoftBack,
  lerp,
  ramp,
  range,
} from '../theme';

export const BRAND_SCENE_DEFAULTS = {
  wordmark: '智慧供应链管理系统',
  tagline: '让审批进度一目了然',
  gold: C.gold,
};

export type BrandSceneProps = typeof BRAND_SCENE_DEFAULTS;

const ICON = 148;
const CENTER_X = 960;
const CENTER_Y = 510;
const START_ICON_LEFT = CENTER_X - ICON / 2;
const ICON_TOP = CENTER_Y - ICON / 2;
const WORD_FONT = 78;
const WORD_GAP = 2;
const ICON_WORD_GAP = 42;

const arcScaleAt = (frame: number) => lerp(4.5, 1, range(frame, 4, 26, easeInOut));

const ArcGlyph: React.FC<{
  scale: number;
  spinTeal: number;
  spinGold: number;
  opacity: number;
  gold: string;
  ghost?: boolean;
}> = ({ scale, spinTeal, spinGold, opacity, gold, ghost = false }) => (
  <div
    style={{
      position: 'absolute',
      left: START_ICON_LEFT,
      top: ICON_TOP,
      width: ICON,
      height: ICON,
      opacity,
      transform: `scale(${scale.toFixed(4)})`,
      transformOrigin: '50% 50%',
      pointerEvents: 'none',
    }}
  >
    <svg
      viewBox="0 0 148 148"
      style={{ width: '100%', height: '100%', overflow: 'visible', display: 'block' }}
    >
      <defs>
        <filter id={ghost ? 'brand-arc-ghost' : 'brand-arc-glow'} x="-40%" y="-40%" width="180%" height="180%">
          <feGaussianBlur stdDeviation={ghost ? 2.5 : 4.5} />
        </filter>
      </defs>

      {/* 青色主弧 */}
      <g transform={`rotate(${spinTeal.toFixed(2)} 74 74)`}>
        {!ghost ? (
          <circle
            cx={74}
            cy={74}
            r={66}
            fill="none"
            stroke="rgba(37,188,166,0.7)"
            strokeWidth={11}
            pathLength={100}
            strokeDasharray="28.5 21.5"
            strokeLinecap="round"
            filter="url(#brand-arc-glow)"
          />
        ) : null}
        <circle
          cx={74}
          cy={74}
          r={66}
          fill="none"
          stroke="#27bca6"
          strokeWidth={7.2}
          pathLength={100}
          strokeDasharray="28.5 21.5"
          strokeLinecap="round"
        />
        {!ghost ? (
          <circle
            cx={74}
            cy={74}
            r={66}
            fill="none"
            stroke="rgba(226,255,249,0.88)"
            strokeWidth={2.1}
            pathLength={100}
            strokeDasharray="28.5 21.5"
            strokeLinecap="round"
          />
        ) : null}
      </g>

      {/* 金色副弧，与青弧错开半圈 */}
      <g transform={`rotate(${(spinGold + 180).toFixed(2)} 74 74)`}>
        {!ghost ? (
          <circle
            cx={74}
            cy={74}
            r={54}
            fill="none"
            stroke={alpha(gold, 0.68)}
            strokeWidth={10}
            pathLength={100}
            strokeDasharray="27 23"
            strokeLinecap="round"
            filter="url(#brand-arc-glow)"
          />
        ) : null}
        <circle
          cx={74}
          cy={74}
          r={54}
          fill="none"
          stroke={gold}
          strokeWidth={6.2}
          pathLength={100}
          strokeDasharray="27 23"
          strokeLinecap="round"
        />
        {!ghost ? (
          <circle
            cx={74}
            cy={74}
            r={54}
            fill="none"
            stroke="rgba(255,247,216,0.84)"
            strokeWidth={1.8}
            pathLength={100}
            strokeDasharray="27 23"
            strokeLinecap="round"
          />
        ) : null}
      </g>
    </svg>
  </div>
);

export const BrandScene: React.FC<Partial<BrandSceneProps>> = ({
  wordmark = BRAND_SCENE_DEFAULTS.wordmark,
  tagline = BRAND_SCENE_DEFAULTS.tagline,
  gold = BRAND_SCENE_DEFAULTS.gold,
}) => {
  const frame = useCurrentFrame();
  const chars = [...wordmark];
  const wordWidth = chars.length * WORD_FONT + Math.max(0, chars.length - 1) * WORD_GAP;
  const groupWidth = ICON + ICON_WORD_GAP + wordWidth;
  const finalIconLeft = (1920 - groupWidth) / 2;
  const wordLeft = finalIconLeft + ICON + ICON_WORD_GAP;
  const shiftDistance = START_ICON_LEFT - finalIconLeft;

  const arcScale = arcScaleAt(frame);
  const prevScale1 = arcScaleAt(frame - 1);
  const prevScale2 = arcScaleAt(frame - 2);
  const speed = Math.abs(arcScale - prevScale1);
  const trail = clamp01(speed / 0.24);
  const contract = range(frame, 4, 26, easeInOut);
  const spinTeal = -150 * (1 - range(frame, 4, 28, easeOut));
  const spinGold = 115 * (1 - range(frame, 4, 28, easeOut));
  const arcOpacity = ramp(frame, 0, 8, easeOut) * (1 - ramp(frame, 27, 9, easeOut));

  const iconOpacity = ramp(frame, 28, 6, easeOut);
  const iconPop = ramp(frame, 28, 10, easeSoftBack);
  const iconScale = 0.72 + 0.28 * iconPop;
  const shift = ramp(frame, 36, 11, easeInOut);
  const iconX = START_ICON_LEFT - shiftDistance * shift;

  const haloR = lerp(330, 92, contract);
  const haloOpacity = lerp(0.5, 0.24, contract) * (1 - ramp(frame, 30, 18, easeOut));

  const wave = ramp(frame, 34, 18, easeOut);
  const waveOn = frame >= 34 && frame <= 52;

  const tagIn = ramp(frame, 50, 12, easeOut);
  const tagBlur = (1 - tagIn) * 3;

  return (
    <StageBackdrop warm brightAt={{ x: 50, y: 46 }}>
      {/* 收束时随大环坍缩的能量光晕 */}
      <div
        style={{
          position: 'absolute',
          left: CENTER_X - haloR,
          top: CENTER_Y - haloR,
          width: haloR * 2,
          height: haloR * 2,
          borderRadius: '50%',
          background:
            'radial-gradient(circle, rgba(42,191,168,0.36) 0%, rgba(42,191,168,0.11) 38%, rgba(247,196,59,0.045) 58%, rgba(0,0,0,0) 72%)',
          opacity: haloOpacity,
          pointerEvents: 'none',
        }}
      />

      {/* 收束刹车时的单圈冲击波 */}
      {waveOn && wave > 0 && wave < 1 ? (
        <div
          style={{
            position: 'absolute',
            left: CENTER_X - lerp(wave, 74, 176),
            top: CENTER_Y - lerp(wave, 74, 176),
            width: lerp(wave, 148, 352),
            height: lerp(wave, 148, 352),
            borderRadius: '50%',
            boxSizing: 'border-box',
            border: `${lerp(wave, 2.2, 0.7).toFixed(2)}px solid ${alpha(gold, 0.58 * (1 - wave))}`,
            boxShadow: `0 0 ${lerp(wave, 8, 20).toFixed(1)}px ${alpha(gold, 0.28 * (1 - wave))}`,
            pointerEvents: 'none',
          }}
        />
      ) : null}

      {/* 运动残影只在高速收束段出现 */}
      {trail > 0.02 ? (
        <>
          <ArcGlyph
            scale={prevScale2}
            spinTeal={spinTeal}
            spinGold={spinGold}
            opacity={arcOpacity * 0.1 * trail}
            gold={gold}
            ghost
          />
          <ArcGlyph
            scale={prevScale1}
            spinTeal={spinTeal}
            spinGold={spinGold}
            opacity={arcOpacity * 0.2 * trail}
            gold={gold}
            ghost
          />
        </>
      ) : null}

      {arcOpacity > 0.001 ? (
        <ArcGlyph
          scale={arcScale}
          spinTeal={spinTeal}
          spinGold={spinGold}
          opacity={arcOpacity}
          gold={gold}
        />
      ) : null}

      {/* 品牌黄圆角图标托底，露出真实 dog.svg */}
      <div
        style={{
          position: 'absolute',
          left: iconX,
          top: ICON_TOP,
          width: ICON,
          height: ICON,
          boxSizing: 'border-box',
          borderRadius: 40,
          padding: 18,
          background: `linear-gradient(150deg, ${gold} 0%, #f5b82d 100%)`,
          border: '2px solid rgba(255,255,255,0.38)',
          boxShadow:
            '0 28px 76px rgba(0,8,9,0.42), 0 0 0 1px rgba(255,226,136,0.24), 0 0 74px rgba(247,196,59,0.24), inset 0 2px 0 rgba(255,255,255,0.48)',
          opacity: iconOpacity,
          transform: `scale(${iconScale.toFixed(4)})`,
          transformOrigin: '50% 50%',
          overflow: 'hidden',
          pointerEvents: 'none',
        }}
      >
        <div
          style={{
            position: 'absolute',
            inset: 0,
            background: 'linear-gradient(145deg, rgba(255,255,255,0.28), rgba(255,255,255,0) 44%)',
          }}
        />
        <div style={{ position: 'relative', width: 108, height: 108, margin: '2px auto 0' }}>
          <DogLogo size={108} />
        </div>
      </div>

      {/* 中文九字字标：逐字找位，开始前不占视觉焦点 */}
      <div
        style={{
          position: 'absolute',
          left: wordLeft,
          top: CENTER_Y - 45,
          height: 90,
          display: 'flex',
          alignItems: 'center',
          fontFamily: FONT_CN,
          pointerEvents: 'none',
        }}
      >
        {chars.map((ch, i) => {
          const start = 42 + i * 1.35;
          const p = ramp(frame, start, 10, easeOut);
          const blur = (1 - p) * 4.5;
          return (
            <span
              key={`${ch}-${i}`}
              style={{
                width: WORD_FONT,
                marginRight: i === chars.length - 1 ? 0 : WORD_GAP,
                color: '#f7fbfa',
                fontSize: WORD_FONT,
                lineHeight: '90px',
                fontWeight: 850,
                letterSpacing: '-0.04em',
                whiteSpace: 'pre',
                textAlign: 'center',
                opacity: p,
                transform: `translateX(${((1 - p) * 22).toFixed(2)}px) translateY(${((1 - p) * 3).toFixed(2)}px)`,
                filter: blur > 0.05 ? `blur(${blur.toFixed(2)}px)` : undefined,
                textShadow: '0 8px 26px rgba(0,10,11,0.34)',
              }}
            >
              {ch}
            </span>
          );
        })}
      </div>

      {/* 金色标语整行落定，之后保持 2.7 秒以上完全静止 */}
      <div
        style={{
          position: 'absolute',
          left: 0,
          right: 0,
          top: 590,
          textAlign: 'center',
          color: gold,
          fontFamily: FONT_CN,
          fontSize: 34,
          lineHeight: 1.2,
          fontWeight: 720,
          letterSpacing: '0.13em',
          whiteSpace: 'nowrap',
          opacity: tagIn,
          transform: `translateY(${((1 - tagIn) * 14).toFixed(2)}px)`,
          filter: tagBlur > 0.05 ? `blur(${tagBlur.toFixed(2)}px)` : undefined,
          textShadow: `0 4px 22px ${alpha(gold, 0.16)}`,
          pointerEvents: 'none',
        }}
      >
        {tagline}
      </div>

      <AbsoluteFill style={{ pointerEvents: 'none', boxShadow: 'inset 0 0 150px rgba(0,10,11,0.46)' }} />
    </StageBackdrop>
  );
};

BrandScene.displayName = 'BrandScene';
