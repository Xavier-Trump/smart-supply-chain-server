import React from 'react';
import {
  AbsoluteFill,
  Img,
  staticFile,
  useCurrentFrame,
} from 'remotion';
import {
  BrandLockup,
  COLORS,
  DarkStage,
  EASE,
  FONT_CN,
  FONT_NUM,
  TopMeta,
  alpha,
  clamp01,
  ramp,
  softShadow,
} from '../theme';

export const WORKFLOW_DEFAULTS = {
  eyebrow: 'WORKFLOW DEFINITION · 流程定义',
  headlineLead: '流程怎么走',
  headlineAccent: '画出来。',
  subtitle: '拖拽节点，连成一张清晰的流程图。',
  steps: '拖拽节点,条件分支,并行会签,发布运行',
  accent: COLORS.mint,
};

export type WorkflowCanvasProps = typeof WORKFLOW_DEFAULTS;

const IMG_W = 2444;
const IMG_H = 1068;
const BOARD_W = 1180;
const BOARD_H = (BOARD_W * IMG_H) / IMG_W;
const BOARD_LEFT = 620;
const BOARD_TOP = 204;

const XS = 2444 / 1527.5;
const YS = 1068 / 667.29;

type NodeBox = {
  x: number;
  y: number;
  w: number;
  h: number;
};

// Coordinates come from src/ui-layout.json's flow node boxes, remapped into the
// 2444×1068 flow-diagram.png texture crop.
const NODE_BOXES: NodeBox[] = [
  { x: 204.0, y: 540.7, w: 82.9, h: 82.9 },
  { x: 501.9, y: 526.9, w: 268.3, h: 110.5 },
  { x: 985.2, y: 540.7, w: 82.9, h: 82.9 },
  { x: 1283.2, y: 406.5, w: 268.3, h: 110.5 },
  { x: 1283.2, y: 647.3, w: 268.3, h: 110.5 },
  { x: 1766.5, y: 540.7, w: 82.9, h: 82.9 },
  { x: 2157.1, y: 540.7, w: 82.9, h: 82.9 },
];

const NODE_WINDOWS: Array<[number, number]> = [
  [44, 60],
  [58, 80],
  [76, 94],
  [96, 124],
  [96, 124],
  [126, 146],
  [146, 172],
];

type Segment = {
  d: string;
  start: number;
  duration: number;
};

const SEGMENTS: Segment[] = [
  { d: 'M 328.3 582.2 L 501.9 582.2', start: 44, duration: 14 },
  { d: 'M 770.2 582.2 L 985.2 582.2', start: 58, duration: 14 },
  {
    d: 'M 1068.1 582.2 L 1178 582.2 L 1178 461.8 L 1283.2 461.8',
    start: 72,
    duration: 30,
  },
  {
    d: 'M 1068.1 582.2 L 1178 582.2 L 1178 702.6 L 1283.2 702.6',
    start: 72,
    duration: 30,
  },
  {
    d: 'M 1551.5 461.8 L 1655 461.8 L 1655 582.2 L 1766.5 582.2',
    start: 102,
    duration: 26,
  },
  {
    d: 'M 1551.5 702.6 L 1655 702.6 L 1655 582.2 L 1766.5 582.2',
    start: 102,
    duration: 26,
  },
  { d: 'M 1849.8 582.2 L 2157.1 582.2', start: 128, duration: 20 },
];

const fadeWindow = (frame: number, start: number, end: number, rampLen = 8) => {
  const up = ramp(frame, start, rampLen, EASE.out);
  const down = ramp(frame, end, 10, EASE.out);
  return clamp01(up - down);
};

const WorkflowStep: React.FC<{
  label: string;
  index: number;
  active: number;
  appear: number;
}> = ({ label, index, active, appear }) => (
  <div
    style={{
      height: 52,
      display: 'flex',
      alignItems: 'center',
      gap: 16,
      opacity: appear * (0.58 + 0.42 * active),
      transform: `translateX(${((1 - appear) * -16 + active * 8).toFixed(2)}px)`,
      color: active > 0.5 ? '#f2fffb' : '#a8cbc3',
      fontSize: 32,
      lineHeight: 1,
      fontWeight: active > 0.5 ? 760 : 560,
      whiteSpace: 'nowrap',
    }}
  >
    <div
      style={{
        width: 44,
        height: 44,
        borderRadius: 14,
        display: 'grid',
        placeItems: 'center',
        background: active > 0.5 ? alpha(COLORS.mint, 0.17) : 'rgba(255,255,255,0.045)',
        border: `1.5px solid ${
          active > 0.5 ? alpha(COLORS.mint, 0.54) : 'rgba(179,226,216,0.15)'
        }`,
        boxShadow: active > 0.5 ? `0 0 22px ${alpha(COLORS.mint, 0.2)}` : undefined,
        color: active > 0.5 ? COLORS.mint : '#89b2aa',
        fontFamily: FONT_NUM,
        fontSize: 22,
        fontWeight: 700,
      }}
    >
      {String(index + 1).padStart(2, '0')}
    </div>
    {label}
  </div>
);

export const WorkflowCanvas: React.FC<Partial<WorkflowCanvasProps>> = ({
  eyebrow = WORKFLOW_DEFAULTS.eyebrow,
  headlineLead = WORKFLOW_DEFAULTS.headlineLead,
  headlineAccent = WORKFLOW_DEFAULTS.headlineAccent,
  subtitle = WORKFLOW_DEFAULTS.subtitle,
  steps = WORKFLOW_DEFAULTS.steps,
  accent = WORKFLOW_DEFAULTS.accent,
}) => {
  const frame = useCurrentFrame();
  const stepItems = steps
    .split(/[,，]/)
    .map((item) => item.trim())
    .filter(Boolean);

  const headerIn = ramp(frame, 0, 18, EASE.out);
  const copyLead = ramp(frame, 2, 24, EASE.outStrong);
  const copyAccent = ramp(frame, 12, 24, EASE.outStrong);
  const subIn = ramp(frame, 22, 18, EASE.out);
  const boardIn = ramp(frame, 0, 36, EASE.outStrong);
  const boardOpacity = ramp(frame, 0, 14, EASE.out);

  const stepActive = [
    fadeWindow(frame, 42, 78, 8),
    fadeWindow(frame, 74, 104, 8),
    fadeWindow(frame, 100, 146, 8),
    ramp(frame, 144, 12, EASE.out),
  ];
  const statusIn = ramp(frame, 148, 16, EASE.outStrong);

  return (
    <DarkStage brightAt={{ x: 71, y: 39 }} warmAt={{ x: 12, y: 92 }}>
      <div style={{ opacity: headerIn }}>
        <BrandLockup tone="dark" />
        <TopMeta tone="dark">02 / WORKFLOW DEFINITION · 流程定义</TopMeta>
      </div>

      {/* left copy */}
      <div style={{ position: 'absolute', left: 96, top: 238, width: 470 }}>
        <div
          style={{
            fontFamily: FONT_NUM,
            fontSize: 25,
            lineHeight: 1,
            fontWeight: 650,
            letterSpacing: '0.2em',
            color: accent,
            opacity: headerIn,
            transform: `translateY(${((1 - headerIn) * 14).toFixed(2)}px)`,
            whiteSpace: 'nowrap',
          }}
        >
          {eyebrow}
        </div>
        <div
          style={{
            marginTop: 26,
            fontFamily: FONT_CN,
            fontSize: 82,
            lineHeight: 1.12,
            fontWeight: 860,
            letterSpacing: '-0.045em',
            textShadow: '0 12px 34px rgba(0,9,10,0.28)',
          }}
        >
          <div style={{ overflow: 'hidden', paddingBottom: 4 }}>
            <div
              style={{
                color: '#f5fbfa',
                transform: `translateY(${((1 - copyLead) * 88).toFixed(2)}px)`,
                whiteSpace: 'nowrap',
              }}
            >
              {headlineLead}
            </div>
          </div>
          <div style={{ overflow: 'hidden', paddingBottom: 4 }}>
            <div
              style={{
                color: accent,
                transform: `translateY(${((1 - copyAccent) * 88).toFixed(2)}px)`,
                whiteSpace: 'nowrap',
              }}
            >
              {headlineAccent}
            </div>
          </div>
        </div>
        <div
          style={{
            marginTop: 26,
            fontFamily: FONT_CN,
            fontSize: 32,
            lineHeight: 1.5,
            color: COLORS.mutedDark,
            opacity: subIn,
            transform: `translateY(${((1 - subIn) * 14).toFixed(2)}px)`,
            whiteSpace: 'nowrap',
          }}
        >
          {subtitle}
        </div>
        <div style={{ marginTop: 34, display: 'flex', flexDirection: 'column', gap: 6 }}>
          {stepItems.map((step, i) => (
            <WorkflowStep
              key={step}
              label={step}
              index={i}
              active={stepActive[Math.min(i, stepActive.length - 1)] ?? 0}
              appear={ramp(frame, 32 + i * 5, 16, EASE.out)}
            />
          ))}
        </div>
      </div>

      {/* real workflow screenshot board */}
      <div
        style={{
          position: 'absolute',
          left: BOARD_LEFT,
          top: BOARD_TOP,
          width: BOARD_W,
          height: BOARD_H,
          perspective: 1800,
          opacity: boardOpacity,
          pointerEvents: 'none',
        }}
      >
        <div
          style={{
            position: 'absolute',
            inset: 0,
            borderRadius: 24,
            overflow: 'hidden',
            border: '2px solid rgba(255,255,255,0.48)',
            background: '#f8faf9',
            boxShadow: `0 36px 96px rgba(0,9,10,0.56), 0 0 0 1.5px rgba(255,255,255,0.12)`,
            transform: `translate3d(${((1 - boardIn) * 120).toFixed(2)}px, ${(
              (1 - boardIn) * 32
            ).toFixed(2)}px, 0) rotateY(${(-7.5 * (1 - boardIn)).toFixed(3)}deg) rotateX(${(
              2.2 *
              (1 - boardIn)
            ).toFixed(3)}deg) scale(${(0.915 + 0.085 * boardIn).toFixed(4)})`,
            transformOrigin: '50% 50%',
          }}
        >
          <Img
            src={staticFile('textures/live/flow-diagram.png')}
            style={{ width: '100%', height: '100%', display: 'block' }}
          />
          <svg
            viewBox={`0 0 ${IMG_W} ${IMG_H}`}
            style={{ position: 'absolute', inset: 0, width: '100%', height: '100%', overflow: 'visible' }}
          >
            <defs>
              <filter id="flowGlow" x="-30%" y="-30%" width="160%" height="160%">
                <feGaussianBlur stdDeviation="5.5" result="blur" />
                <feMerge>
                  <feMergeNode in="blur" />
                  <feMergeNode in="SourceGraphic" />
                </feMerge>
              </filter>
              <linearGradient id="flowStroke" x1="0" y1="0" x2="1" y2="0">
                <stop offset="0" stopColor="#69dfcb" />
                <stop offset="0.55" stopColor="#21aa92" />
                <stop offset="1" stopColor="#ef9a3d" />
              </linearGradient>
            </defs>

            {SEGMENTS.map((segment, i) => {
              const p = ramp(frame, segment.start, segment.duration, EASE.out);
              if (p <= 0) return null;
              return (
                <g key={i}>
                  <path
                    d={segment.d}
                    fill="none"
                    stroke={alpha('#22b29a', 0.27)}
                    strokeWidth={14}
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeDasharray={1}
                    strokeDashoffset={1 - p}
                    pathLength={1}
                  />
                  <path
                    d={segment.d}
                    fill="none"
                    stroke="url(#flowStroke)"
                    strokeWidth={5.4}
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeDasharray={1}
                    strokeDashoffset={1 - p}
                    pathLength={1}
                    filter="url(#flowGlow)"
                  />
                </g>
              );
            })}

            {NODE_BOXES.map((box, i) => {
              const [start, end] = NODE_WINDOWS[i];
              const visible = frame >= start && frame <= end;
              if (!visible) return null;
              const p = fadeWindow(frame, start, end, 7);
              const circle = i === 0 || i === 2 || i === 5 || i === 6;
              return (
                <g key={i} opacity={p}>
                  <rect
                    x={box.x - 6}
                    y={box.y - 6}
                    width={box.w + 12}
                    height={box.h + 12}
                    rx={circle ? box.w / 2 + 6 : 22}
                    fill={alpha('#5cdcc8', 0.11)}
                    stroke={i === 3 || i === 4 ? '#1bb59c' : '#10a58f'}
                    strokeWidth={7}
                    filter="url(#flowGlow)"
                  />
                  <rect
                    x={box.x - 6}
                    y={box.y - 6}
                    width={box.w + 12}
                    height={box.h + 12}
                    rx={circle ? box.w / 2 + 6 : 22}
                    fill="none"
                    stroke="#f3fffc"
                    strokeWidth={2.2}
                  />
                </g>
              );
            })}
          </svg>

          {/* final validation highlight */}
          {statusIn > 0.01 ? (
            <div
              style={{
                position: 'absolute',
                right: 20,
                bottom: 20,
                padding: '12px 22px',
                borderRadius: 999,
                display: 'flex',
                alignItems: 'center',
                gap: 12,
                background: 'rgba(8,39,40,0.92)',
                border: `1.5px solid ${alpha(COLORS.mint, 0.55)}`,
                boxShadow: `0 14px 30px rgba(0,20,18,0.24), 0 0 24px ${alpha(COLORS.mint, 0.16)}`,
                opacity: statusIn,
                transform: `translateY(${((1 - statusIn) * 12).toFixed(2)}px) scale(${(
                  0.92 +
                  0.08 * statusIn
                ).toFixed(4)})`,
                color: '#eefcf8',
                fontSize: 32,
                fontWeight: 720,
                letterSpacing: '0.03em',
              }}
            >
              <svg width={24} height={24} viewBox="0 0 24 24" fill="none">
                <circle cx={12} cy={12} r={10} fill={alpha(COLORS.mint, 0.2)} />
                <path
                  d="M7.4 12.2l3.1 3.1 6.2-6.6"
                  stroke={COLORS.mint}
                  strokeWidth={2.4}
                  strokeLinecap="round"
                  strokeLinejoin="round"
                />
              </svg>
              校验通过 · 已保存
            </div>
          ) : null}
        </div>
      </div>

      {/* board footer metadata */}
      <div
        style={{
          position: 'absolute',
          left: BOARD_LEFT + 4,
          width: BOARD_W - 8,
          top: BOARD_TOP + BOARD_H + 24,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          opacity: ramp(frame, 150, 16, EASE.out),
          transform: `translateY(${((1 - ramp(frame, 150, 16, EASE.out)) * 10).toFixed(2)}px)`,
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', gap: 12, color: '#c7e7df', fontSize: 32 }}>
          <span style={{ width: 9, height: 9, borderRadius: '50%', background: COLORS.mint }} />
          7 个节点 · 7 条连线
        </div>
        <div
          style={{
            fontFamily: FONT_NUM,
            color: '#93c8be',
            fontSize: 22,
            letterSpacing: '0.13em',
          }}
        >
          BPMN 2.0 · WORKFLOW CANVAS
        </div>
      </div>
    </DarkStage>
  );
};

WorkflowCanvas.displayName = 'WorkflowCanvas';
