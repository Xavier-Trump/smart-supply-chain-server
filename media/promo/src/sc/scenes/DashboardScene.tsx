import React from 'react';
import { AbsoluteFill, Img, staticFile, useCurrentFrame } from 'remotion';
import {
  C,
  alpha,
  easeInOut,
  easeOut,
  easeSoft,
  easeSoftBack,
  ramp,
  range,
} from '../theme';

export const DASHBOARD_SCENE_DEFAULTS = {
  emphasisColor: C.gold,
  dimOpacity: 0.48,
  pushScale: 1.012,
};

export type DashboardSceneProps = typeof DASHBOARD_SCENE_DEFAULTS;

type Region = {
  x: number;
  y: number;
  w: number;
  h: number;
  r: number;
  start: number;
  label: string;
};

// 与 dashboard-flow.png（1920×1080 设计坐标）的六个真实区域同坐标。
const REGIONS: Region[] = [
  { x: 310, y: 165, w: 378, h: 119, r: 18, start: 18, label: '我的待办 12' },
  { x: 710, y: 165, w: 378, h: 119, r: 18, start: 30, label: '我的已办 50' },
  { x: 1110, y: 165, w: 378, h: 119, r: 18, start: 42, label: '我发起的 46' },
  { x: 1510, y: 165, w: 379, h: 119, r: 18, start: 54, label: '流程定义 16' },
  { x: 310, y: 309, w: 972, h: 491, r: 22, start: 66, label: '流程趋势' },
  { x: 1304, y: 309, w: 586, h: 491, r: 22, start: 78, label: '最新待办' },
];

export const DashboardScene: React.FC<Partial<DashboardSceneProps>> = ({
  emphasisColor = DASHBOARD_SCENE_DEFAULTS.emphasisColor,
  dimOpacity = DASHBOARD_SCENE_DEFAULTS.dimOpacity,
  pushScale = DASHBOARD_SCENE_DEFAULTS.pushScale,
}) => {
  const frame = useCurrentFrame();
  const enter = ramp(frame, 0, 18, easeSoft);
  // 98f 前全部落定，给末段留出 31f（1.03s）的完整静止阅读窗口。
  const push = range(frame, 86, 98, easeInOut);
  const wrapperScale = 0.965 + 0.035 * enter + (pushScale - 1) * push;
  const wrapperY = 38 * (1 - enter);
  const wrapperRadius = 28 * (1 - enter);
  const tintOpacity = 0.13 + 0.08 * enter;

  return (
    <AbsoluteFill style={{ background: C.deep, overflow: 'hidden' }}>
      <div
        style={{
          position: 'absolute',
          left: 0,
          top: 0,
          width: 1920,
          height: 1080,
          overflow: 'hidden',
          borderRadius: wrapperRadius,
          boxShadow: '0 42px 120px rgba(0,8,10,0.62)',
          transformOrigin: '50% 50%',
          transform: `translateY(${wrapperY.toFixed(2)}px) scale(${wrapperScale.toFixed(5)})`,
        }}
      >
        <Img
          src={staticFile('textures/live/dashboard-flow.png')}
          style={{
            width: '100%',
            height: '100%',
            display: 'block',
            objectFit: 'cover',
            filter: `brightness(${(1 - dimOpacity * 0.68).toFixed(3)}) saturate(0.72) contrast(0.96)`,
          }}
        />
        <AbsoluteFill
          style={{
            background:
              'linear-gradient(155deg, rgba(5,28,29,0.42), rgba(5,28,29,0.14) 48%, rgba(5,28,29,0.36))',
            opacity: tintOpacity,
            pointerEvents: 'none',
          }}
        />

        {REGIONS.map((region, i) => {
          const draw = ramp(frame, region.start, 8, easeOut);
          const lit = ramp(frame, region.start + 6, 10, easeOut);
          const rise = ramp(frame, region.start + 6, 10, easeSoftBack);
          const cometFade = 1 - ramp(frame, region.start + 10, 10, easeOut);
          const elevation = -4.5 * rise;
          const scale = 1 + 0.009 * rise;
          const pulse = lit * (1 - lit) * 4;
          const opacity = Math.min(1, lit * 1.08);

          return (
            <div
              key={region.label}
              style={{
                position: 'absolute',
                left: region.x,
                top: region.y,
                width: region.w,
                height: region.h,
                borderRadius: region.r,
                overflow: 'hidden',
                transformOrigin: '50% 50%',
                transform: `translateY(${elevation.toFixed(2)}px) scale(${scale.toFixed(4)})`,
                opacity,
                boxShadow:
                  lit > 0.001
                    ? `0 ${(10 + 10 * lit).toFixed(1)}px ${(28 + 22 * lit).toFixed(1)}px rgba(0,16,16,${(0.24 * lit).toFixed(3)}), 0 0 ${(24 * pulse).toFixed(1)}px ${alpha(emphasisColor, 0.2 * lit)}`
                    : undefined,
                border: `1.5px solid ${alpha(emphasisColor, 0.7 * lit)}`,
                boxSizing: 'border-box',
                background: '#fff',
              }}
            >
              {/* 同一张 2x 真实截图，按区域精确裁切，不放大正文 */}
              <Img
                src={staticFile('textures/live/dashboard-flow.png')}
                style={{
                  position: 'absolute',
                  left: -region.x,
                  top: -region.y,
                  width: 1920,
                  height: 1080,
                  display: 'block',
                  maxWidth: 'none',
                  filter: 'brightness(1.035) saturate(1.03) contrast(1.015)',
                }}
              />
              <div
                style={{
                  position: 'absolute',
                  inset: 0,
                  borderRadius: region.r,
                  background: `radial-gradient(90% 70% at 50% 0%, ${alpha(emphasisColor, 0.13 * pulse + 0.045 * lit)}, rgba(0,0,0,0) 72%)`,
                  pointerEvents: 'none',
                }}
              />

              <svg
                width={region.w}
                height={region.h}
                viewBox={`0 0 ${region.w} ${region.h}`}
                style={{ position: 'absolute', inset: 0, overflow: 'visible', pointerEvents: 'none' }}
              >
                <defs>
                  <filter id={`dash-glow-${i}`} x="-20%" y="-20%" width="140%" height="140%">
                    <feGaussianBlur stdDeviation="4" />
                  </filter>
                </defs>
                <rect
                  x={1.5}
                  y={1.5}
                  width={region.w - 3}
                  height={region.h - 3}
                  rx={region.r - 1.5}
                  fill="none"
                  stroke={emphasisColor}
                  strokeWidth={3.2}
                  pathLength={100}
                  strokeDasharray={100}
                  strokeDashoffset={100 * (1 - draw)}
                  opacity={0.34 + 0.34 * lit}
                />
                {draw > 0 && cometFade > 0.001 ? (
                  <>
                    <rect
                      x={1.5}
                      y={1.5}
                      width={region.w - 3}
                      height={region.h - 3}
                      rx={region.r - 1.5}
                      fill="none"
                      stroke={emphasisColor}
                      strokeWidth={6}
                      strokeLinecap="round"
                      pathLength={100}
                      strokeDasharray="18 100"
                      strokeDashoffset={18 - 100 * draw}
                      opacity={0.86 * cometFade}
                      filter={`url(#dash-glow-${i})`}
                    />
                    <rect
                      x={1.5}
                      y={1.5}
                      width={region.w - 3}
                      height={region.h - 3}
                      rx={region.r - 1.5}
                      fill="none"
                      stroke="#fff7de"
                      strokeWidth={2.2}
                      strokeLinecap="round"
                      pathLength={100}
                      strokeDasharray="18 100"
                      strokeDashoffset={18 - 100 * draw}
                      opacity={cometFade}
                    />
                  </>
                ) : null}
              </svg>
            </div>
          );
        })}
      </div>

      {/* 画面外框暗角只压在边缘，不遮正文 */}
      <AbsoluteFill
        style={{
          pointerEvents: 'none',
          boxShadow: 'inset 0 0 120px rgba(0,10,11,0.44)',
          opacity: 0.38 + 0.32 * enter,
        }}
      />
    </AbsoluteFill>
  );
};

DashboardScene.displayName = 'DashboardScene';
