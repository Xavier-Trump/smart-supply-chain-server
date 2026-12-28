import React from 'react';
import { Easing, useCurrentFrame } from 'remotion';
import {
  C,
  DogLogo,
  FONT_CN,
  alpha,
  clamp01,
  easeInOut,
  easeOut,
  lerp,
  mixHex,
  ramp,
} from '../theme';

export const APPROVAL_SCENE_DEFAULTS = {
  eyebrow: '并行审批 · PARALLEL GATEWAY',
  titleLead: '并行审批：同级部门',
  titleHighlight: '全部通过',
  titleTail: '，才继续放行',
  brandName: '智慧供应链管理系统',
  flowName: '采购申请审批 · 华东仓扫码设备',
  departmentLabel: '部门审批',
  financeLabel: '财务核算',
  purchaseLabel: '采购复核',
  finishLabel: '审批完成',
  waitChip: '等待采购复核 · 1 / 2',
  unlockedChip: '全部通过 · 汇合放行',
  noteParallelLead: '并行',
  noteParallel: '财务核算与采购复核同时推进',
  noteConditionLead: '放行条件',
  noteCondition: '同级部门全部通过后汇合',
};

export type ApprovalSceneProps = typeof APPROVAL_SCENE_DEFAULTS;

const CANVAS_LEFT = 92;
const CANVAS_TOP = 248;
const CANVAS_W = 1736;
const CANVAS_H = 620;
const TOPBAR_H = 82;
const DIAGRAM_H = CANVAS_H - TOPBAR_H;

const HUB_X = 1288;
const HUB_Y = 270;
const HUB_SIZE = 116;
const NODE_X = 438;
const NODE_SIZE = 48;
const CARD_X = 42;
const CARD_W = 360;
const CARD_H = 94;
const ROW_Y = [82, 208, 334, 460];
const PAN_SHIFT = HUB_X - CANVAS_W / 2;

const NEUTRAL = '#8fa8a3';
const NEUTRAL_BORDER = '#cbdcd7';
const NEUTRAL_TEXT = '#637d78';
const ORANGE = '#e47f32';
const ORANGE_BG = '#fff2e6';
const ORANGE_TEXT = '#8d430b';
const GREEN = '#168372';
const GREEN_BORDER = '#178475';
const GREEN_BG = '#e8f7f3';
const GREEN_TEXT = '#105f55';

type Pt = { x: number; y: number };

type CubicSpec = {
  p0: Pt;
  p1: Pt;
  p2: Pt;
  p3: Pt;
};

const cubicPoint = (spec: CubicSpec, u: number): Pt => {
  const v = 1 - u;
  return {
    x:
      v * v * v * spec.p0.x +
      3 * v * v * u * spec.p1.x +
      3 * v * u * u * spec.p2.x +
      u * u * u * spec.p3.x,
    y:
      v * v * v * spec.p0.y +
      3 * v * v * u * spec.p1.y +
      3 * v * u * u * spec.p2.y +
      u * u * u * spec.p3.y,
  };
};

/**
 * 纯模块级弧长表。节点必须沿真实曲线匀速滑动，且 Remotion 每帧渲染必须确定，
 * 因此不使用 DOM 的 getPointAtLength，也不依赖 layout 时机。
 */
const makeCubicGeom = (rowY: number) => {
  const spec: CubicSpec = {
    p0: { x: NODE_X, y: rowY },
    p1: { x: 735, y: rowY },
    p2: { x: 978, y: HUB_Y },
    p3: { x: HUB_X, y: HUB_Y },
  };
  const samples = 1400;
  const cumulative: number[] = [0];
  let prev = cubicPoint(spec, 0);
  let total = 0;
  for (let i = 1; i <= samples; i++) {
    const curr = cubicPoint(spec, i / samples);
    total += Math.hypot(curr.x - prev.x, curr.y - prev.y);
    cumulative.push(total);
    prev = curr;
  }

  const pointAt = (fraction: number): Pt => {
    const target = clamp01(fraction) * total;
    let lo = 0;
    let hi = samples;
    while (lo < hi) {
      const mid = (lo + hi) >> 1;
      if (cumulative[mid] < target) lo = mid + 1;
      else hi = mid;
    }
    const index = Math.max(1, lo);
    const segStart = cumulative[index - 1];
    const segEnd = cumulative[index];
    const within = segEnd > segStart ? (target - segStart) / (segEnd - segStart) : 0;
    const u = (index - 1 + within) / samples;
    return cubicPoint(spec, u);
  };

  return {
    spec,
    length: total,
    pointAt,
    d: `M ${spec.p0.x} ${spec.p0.y} C ${spec.p1.x} ${spec.p1.y}, ${spec.p2.x} ${spec.p2.y}, ${spec.p3.x} ${spec.p3.y}`,
  };
};

const GEOMS = ROW_Y.map(makeCubicGeom);

const outBack = Easing.out(Easing.back(1.7));

type SourceIconKind = 'request' | 'department' | 'finance' | 'purchase';

const SourceIcon: React.FC<{ kind: SourceIconKind; color: string }> = ({ kind, color }) => {
  if (kind === 'request') {
    return (
      <svg width={26} height={26} viewBox="0 0 24 24" fill="none" stroke={color} strokeWidth={1.9}>
        <path d="M6.5 3.5h7.2l3.8 3.8v13.2h-11z" strokeLinejoin="round" />
        <path d="M13.5 3.8V7.6h3.7M9 11.5h6M9 15h4.8" strokeLinecap="round" />
      </svg>
    );
  }
  if (kind === 'department') {
    return (
      <svg width={26} height={26} viewBox="0 0 24 24" fill="none" stroke={color} strokeWidth={1.9}>
        <path d="M4.5 20V8.2h7V20M11.5 20V4.5h8V20M3 20.2h18" strokeLinejoin="round" />
        <path d="M7.2 11.3h1.6M7.2 15h1.6M14.2 8h2.6M14.2 11.7h2.6M14.2 15.4h2" strokeLinecap="round" />
      </svg>
    );
  }
  if (kind === 'finance') {
    return (
      <svg width={26} height={26} viewBox="0 0 24 24" fill="none" stroke={color} strokeWidth={1.9}>
        <circle cx={12} cy={12} r={8.2} />
        <path d="M8.5 8.2l3.5 4 3.5-4M12 12.2v5.2M8.8 13.2h6.4M8.8 16h6.4" strokeLinecap="round" strokeLinejoin="round" />
      </svg>
    );
  }
  return (
    <svg width={26} height={26} viewBox="0 0 24 24" fill="none" stroke={color} strokeWidth={1.9}>
      <path d="M4 8.2l8-4 8 4-8 4zM4 8.4v8.1l8 4V12.4M20 8.4v8.1l-8 4" strokeLinejoin="round" />
      <path d="M8.1 6.2l8 4" />
    </svg>
  );
};

const CheckGlyph: React.FC<{ color: string; size?: number }> = ({ color, size = 22 }) => (
  <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke={color} strokeWidth={2.3}>
    <path d="M5.8 12.4l4.2 4.2 8.2-9" strokeLinecap="round" strokeLinejoin="round" />
  </svg>
);

const LockGlyph: React.FC<{ color: string; size?: number }> = ({ color, size = 38 }) => (
  <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke={color} strokeWidth={1.9}>
    <rect x={5.2} y={10.3} width={13.6} height={9.8} rx={2.2} />
    <path d="M8.2 10.3V8a3.8 3.8 0 0 1 7.6 0v2.3" strokeLinecap="round" />
    <circle cx={12} cy={14.9} r={1.15} fill={color} stroke="none" />
  </svg>
);

const SourceCard: React.FC<{
  x: number;
  y: number;
  label: string;
  status: string;
  icon: SourceIconKind;
  appear: number;
  active: number;
  done: number;
}> = ({ x, y, label, status, icon, appear, active, done }) => {
  const baseBg = mixHex('#ffffff', ORANGE_BG, active * (1 - done));
  const background = mixHex(baseBg, GREEN_BG, done);
  const border = mixHex(mixHex(NEUTRAL_BORDER, ORANGE, active * (1 - done)), GREEN_BORDER, done);
  const iconBg = mixHex(mixHex('#edf4f2', ORANGE, active * (1 - done)), GREEN, done);
  const iconColor = mixHex(mixHex('#66817c', '#ffffff', active), '#ffffff', done);
  const statusColor = mixHex(mixHex(NEUTRAL_TEXT, ORANGE_TEXT, active * (1 - done)), GREEN_TEXT, done);

  return (
    <div
      style={{
        position: 'absolute',
        left: x,
        top: y,
        width: CARD_W,
        height: CARD_H,
        boxSizing: 'border-box',
        borderRadius: 23,
        padding: '0 18px 0 16px',
        display: 'flex',
        alignItems: 'center',
        gap: 14,
        background,
        border: `3px solid ${border}`,
        boxShadow: `0 12px 28px rgba(17,69,62,${(0.07 + 0.08 * done).toFixed(3)})`,
        fontFamily: FONT_CN,
        opacity: appear,
        transform: `translateX(${((1 - appear) * -20).toFixed(2)}px) scale(${(0.97 + 0.03 * appear).toFixed(4)})`,
        transformOrigin: '0 50%',
        zIndex: 4,
      }}
    >
      <div
        style={{
          width: 52,
          height: 52,
          flex: '0 0 52px',
          borderRadius: 16,
          display: 'grid',
          placeItems: 'center',
          background: iconBg,
          color: iconColor,
        }}
      >
        <SourceIcon kind={icon} color={iconColor} />
      </div>
      <div style={{ minWidth: 0, flex: 1 }}>
        <div
          style={{
            color: '#173f3a',
            fontSize: 34,
            lineHeight: 1.06,
            fontWeight: 820,
            letterSpacing: '-0.015em',
            whiteSpace: 'nowrap',
          }}
        >
          {label}
        </div>
        <div
          style={{
            marginTop: 6,
            display: 'flex',
            alignItems: 'center',
            gap: 9,
            color: statusColor,
            fontSize: 32,
            lineHeight: 1,
            fontWeight: 720,
            whiteSpace: 'nowrap',
          }}
        >
          <span
            style={{
              width: 12,
              height: 12,
              flex: '0 0 12px',
              borderRadius: '50%',
              background: border,
            }}
          />
          <span>{status}</span>
        </div>
      </div>
    </div>
  );
};

const MovingNode: React.FC<{
  point: Pt;
  size: number;
  opacity: number;
  icon: SourceIconKind;
  progress: number;
  done: number;
}> = ({ point, size, opacity, icon, progress, done }) => {
  const visual = Math.max(0.1, size);
  const color = mixHex('#607c77', done > 0.5 ? GREEN_TEXT : ORANGE_TEXT, clamp01(progress));
  return (
    <div
      style={{
        position: 'absolute',
        left: point.x - visual / 2,
        top: point.y - visual / 2,
        width: visual,
        height: visual,
        borderRadius: '50%',
        boxSizing: 'border-box',
        background: 'linear-gradient(180deg, #ffffff 0%, #f1f7f4 100%)',
        border: `2px solid ${done > 0.5 ? GREEN_BORDER : '#aac1bc'}`,
        boxShadow: `0 7px 18px rgba(20,67,61,${(0.13 * opacity).toFixed(3)}), inset 0 1px 0 #ffffff`,
        display: 'grid',
        placeItems: 'center',
        color,
        opacity,
        transform: `rotate(${(-4 * (1 - progress)).toFixed(2)}deg)`,
        zIndex: 8,
      }}
    >
      <div style={{ transform: `scale(${Math.min(1, visual / NODE_SIZE).toFixed(3)})` }}>
        {done > 0.55 ? <CheckGlyph color={GREEN_TEXT} /> : <SourceIcon kind={icon} color={color} />}
      </div>
      {progress > 0.015 && done < 0.55 ? (
        <svg
          width={visual + 8}
          height={visual + 8}
          viewBox="0 0 56 56"
          style={{ position: 'absolute', left: -4, top: -4, overflow: 'visible' }}
        >
          <circle cx={28} cy={28} r={26.5} fill="none" stroke="rgba(228,127,50,0.18)" strokeWidth={3} />
          <circle
            cx={28}
            cy={28}
            r={26.5}
            fill="none"
            stroke={ORANGE}
            strokeWidth={3}
            strokeLinecap="round"
            pathLength={1}
            strokeDasharray={1}
            strokeDashoffset={1 - clamp01(progress)}
            transform="rotate(-90 28 28)"
          />
        </svg>
      ) : null}
    </div>
  );
};

const RootStage: React.FC<{ children: React.ReactNode }> = ({ children }) => (
  <div
    style={{
      position: 'absolute',
      inset: 0,
      overflow: 'hidden',
      background: [
        'radial-gradient(820px 540px at 72% 38%, rgba(40,190,164,0.20), transparent 70%)',
        'radial-gradient(640px 450px at 16% 82%, rgba(247,183,51,0.10), transparent 72%)',
        'linear-gradient(150deg, #0d3434, #082425 68%, #061c1d)',
      ].join(','),
      color: '#f5fbf9',
      fontFamily: FONT_CN,
    }}
  >
    <div
      style={{
        position: 'absolute',
        inset: 0,
        opacity: 0.28,
        backgroundImage: 'radial-gradient(rgba(178,224,215,0.38) 1.2px, transparent 1.4px)',
        backgroundSize: '42px 42px',
        WebkitMaskImage: 'radial-gradient(ellipse 82% 78% at 52% 52%, #000, transparent 90%)',
        maskImage: 'radial-gradient(ellipse 82% 78% at 52% 52%, #000, transparent 90%)',
      }}
    />
    {children}
  </div>
);

export const ApprovalScene: React.FC<Partial<ApprovalSceneProps>> = ({
  eyebrow = APPROVAL_SCENE_DEFAULTS.eyebrow,
  titleLead = APPROVAL_SCENE_DEFAULTS.titleLead,
  titleHighlight = APPROVAL_SCENE_DEFAULTS.titleHighlight,
  titleTail = APPROVAL_SCENE_DEFAULTS.titleTail,
  brandName = APPROVAL_SCENE_DEFAULTS.brandName,
  flowName = APPROVAL_SCENE_DEFAULTS.flowName,
  departmentLabel = APPROVAL_SCENE_DEFAULTS.departmentLabel,
  financeLabel = APPROVAL_SCENE_DEFAULTS.financeLabel,
  purchaseLabel = APPROVAL_SCENE_DEFAULTS.purchaseLabel,
  finishLabel = APPROVAL_SCENE_DEFAULTS.finishLabel,
  waitChip = APPROVAL_SCENE_DEFAULTS.waitChip,
  unlockedChip = APPROVAL_SCENE_DEFAULTS.unlockedChip,
  noteParallelLead = APPROVAL_SCENE_DEFAULTS.noteParallelLead,
  noteParallel = APPROVAL_SCENE_DEFAULTS.noteParallel,
  noteConditionLead = APPROVAL_SCENE_DEFAULTS.noteConditionLead,
  noteCondition = APPROVAL_SCENE_DEFAULTS.noteCondition,
}) => {
  const frame = useCurrentFrame();

  const headerIn = ramp(frame, 0, 18, easeOut);
  const canvasIn = ramp(frame, 0, 16, easeOut);
  const notesIn = ramp(frame, 10, 16, easeOut);

  const requestDone = ramp(frame, 3, 11, easeOut);
  const departmentDone = ramp(frame, 12, 16, easeInOut);
  const branchActive = ramp(frame, 28, 15, easeInOut);
  const financeProgress = ramp(frame, 38, 94, easeInOut);
  const purchaseProgress =
    0.42 * ramp(frame, 40, 86, easeInOut) + 0.58 * ramp(frame, 144, 80, easeInOut);
  const financeDone = ramp(frame, 132, 14, easeInOut);
  const purchaseDone = ramp(frame, 220, 14, easeInOut);

  // 238f 前完成业务说明；238–286f 四路真实沿曲线汇入；290–306f 反向擦除。
  const converge = ramp(frame, 238, 48, easeInOut);
  const erase = ramp(frame, 290, 16, easeOut);
  const pan = ramp(frame, 284, 28, easeInOut);
  const hubAppear = ramp(frame, 20, 24, easeOut);
  const hubDone = ramp(frame, 278, 12, easeInOut);
  const ripple = ramp(frame, 282, 30, easeOut);
  const finalTextIn = ramp(frame, 292, 16, easeOut);

  const branchLabelIn = ramp(frame, 40, 12, easeOut);
  const waitLabelIn = ramp(frame, 138, 10, easeOut);

  const cardFade = 1 - ramp(converge, 0.04, 0.2);
  const waitPulse = financeDone * (1 - purchaseDone);
  const hubScale =
    lerp(0.7, 1, hubAppear) *
    (1 + 0.12 * ramp(frame, 278, 8, outBack) - 0.12 * ramp(frame, 286, 10, easeOut));

  const cards = [
    {
      label: '采购申请',
      icon: 'request' as const,
      neutral: '待提交',
      activeText: '提交中',
      done: requestDone,
      active: 1 - requestDone,
      progress: requestDone,
      status: requestDone > 0.66 ? '已提交' : '待提交',
    },
    {
      label: departmentLabel,
      icon: 'department' as const,
      active: ramp(frame, 6, 8, easeOut) * (1 - departmentDone),
      done: departmentDone,
      progress: departmentDone,
      status: departmentDone > 0.66 ? '已通过' : departmentDone > 0.02 ? '仓储部审批中' : '待审批',
    },
    {
      label: financeLabel,
      icon: 'finance' as const,
      active: branchActive * (1 - financeDone),
      done: financeDone,
      progress: financeProgress,
      status: financeDone > 0.66 ? '预算复核已通过' : branchActive > 0.5 ? '预算复核中' : '待核算',
    },
    {
      label: purchaseLabel,
      icon: 'purchase' as const,
      active: branchActive * (1 - purchaseDone),
      done: purchaseDone,
      progress: purchaseProgress,
      status: purchaseDone > 0.66 ? '设备复核已通过' : branchActive > 0.5 ? '设备复核中' : '待复核',
    },
  ];

  return (
    <RootStage>
      <div
        style={{
          position: 'absolute',
          left: 100,
          top: 40,
          fontFamily: FONT_CN,
          opacity: headerIn,
          transform: `translateY(${((1 - headerIn) * 14).toFixed(2)}px)`,
        }}
      >
        <div
          style={{
            color: '#77cfc0',
            fontSize: 32,
            lineHeight: 1.15,
            fontWeight: 760,
            letterSpacing: '0.1em',
            whiteSpace: 'nowrap',
          }}
        >
          {eyebrow}
        </div>
        <div
          style={{
            marginTop: 7,
            maxWidth: 1420,
            color: '#f5fbf9',
            fontSize: 62,
            lineHeight: 1.12,
            fontWeight: 840,
            letterSpacing: '-0.03em',
            whiteSpace: 'nowrap',
            textShadow: '0 7px 28px rgba(0,10,11,0.32)',
          }}
        >
          {titleLead}
          <span style={{ color: C.gold }}>{titleHighlight}</span>
          {titleTail}
        </div>
      </div>

      <div
        style={{
          position: 'absolute',
          right: 102,
          top: 58,
          display: 'flex',
          alignItems: 'center',
          gap: 12,
          color: '#b9d9d3',
          fontSize: 32,
          lineHeight: 1.15,
          fontFamily: FONT_CN,
          opacity: headerIn,
          whiteSpace: 'nowrap',
        }}
      >
        <DogLogo size={48} />
        {brandName}
      </div>

      <div
        style={{
          position: 'absolute',
          left: CANVAS_LEFT,
          top: CANVAS_TOP,
          width: CANVAS_W,
          height: CANVAS_H,
          boxSizing: 'border-box',
          borderRadius: 34,
          overflow: 'hidden',
          background: 'rgba(248,253,252,0.985)',
          border: '1px solid rgba(255,255,255,0.66)',
          boxShadow: '0 36px 110px rgba(0,10,11,0.46)',
          opacity: canvasIn,
          transform: `translateY(${((1 - canvasIn) * 24).toFixed(2)}px) scale(${(0.985 + 0.015 * canvasIn).toFixed(4)})`,
          transformOrigin: '50% 40%',
          fontFamily: FONT_CN,
          color: '#183e3a',
        }}
      >
        <div
          style={{
            position: 'absolute',
            left: 34,
            right: 34,
            top: 0,
            height: TOPBAR_H,
            boxSizing: 'border-box',
            display: 'flex',
            alignItems: 'center',
            borderBottom: '1px solid #dce9e5',
            zIndex: 20,
            background: 'rgba(248,253,252,0.96)',
          }}
        >
          <div
            style={{
              color: '#1b403c',
              fontSize: 34,
              lineHeight: 1,
              fontWeight: 820,
              whiteSpace: 'nowrap',
            }}
          >
            {flowName}
          </div>
          <div style={{ marginLeft: 'auto', display: 'flex', gap: 26, alignItems: 'center' }}>
            {[
              { label: '已通过', color: GREEN },
              { label: '办理中', color: ORANGE },
              { label: '等待汇合', color: NEUTRAL },
            ].map((item) => (
              <div
                key={item.label}
                style={{
                  display: 'flex',
                  alignItems: 'center',
                  gap: 9,
                  color: '#56736e',
                  fontSize: 32,
                  lineHeight: 1,
                  fontWeight: 620,
                  whiteSpace: 'nowrap',
                }}
              >
                <span style={{ width: 13, height: 13, borderRadius: '50%', background: item.color }} />
                {item.label}
              </div>
            ))}
          </div>
        </div>

        <div
          style={{
            position: 'absolute',
            left: 0,
            top: TOPBAR_H,
            width: CANVAS_W,
            height: DIAGRAM_H,
            overflow: 'hidden',
          }}
        >
          <div
            style={{
              position: 'absolute',
              inset: 0,
              transform: `translateX(${(-PAN_SHIFT * pan).toFixed(2)}px)`,
            }}
          >
            <svg
              width={CANVAS_W}
              height={DIAGRAM_H}
              viewBox={`0 0 ${CANVAS_W} ${DIAGRAM_H}`}
              style={{ position: 'absolute', left: 0, top: 0, overflow: 'hidden', zIndex: 1 }}
            >
              <defs>
                <linearGradient id="approval-curve-gradient" x1={NODE_X} y1={0} x2={HUB_X} y2={0} gradientUnits="userSpaceOnUse">
                  <stop offset="0" stopColor="#b8ccc7" />
                  <stop offset="0.48" stopColor="#6c9d95" />
                  <stop offset="1" stopColor="#1f786c" />
                </linearGradient>
              </defs>

              {cards.map((card, index) => {
                const geom = GEOMS[index];
                const appear = ramp(frame, 1 + index * 4, 12, easeOut);
                const draw = ramp(frame, 10 + index * 7, 30, easeOut);
                const offset = erase > 0 ? -erase : 1 - draw;
                const pathOpacity = draw * (1 - 0.92 * clamp01((erase - 0.82) / 0.18));
                const stroke = mixHex(
                  mixHex('#9bb4ae', ORANGE, card.active * (1 - card.done)),
                  GREEN_BORDER,
                  card.done,
                );
                return (
                  <g key={`curve-${index}`} opacity={appear}>
                    <path
                      d={geom.d}
                      fill="none"
                      stroke="#b7cbc6"
                      strokeWidth={4}
                      strokeLinecap="round"
                      strokeDasharray="9 12"
                      opacity={0.22 * draw * (1 - clamp01(erase * 1.1))}
                    />
                    <path
                      d={geom.d}
                      fill="none"
                      stroke={stroke}
                      strokeWidth={5.5}
                      strokeLinecap="round"
                      pathLength={1}
                      strokeDasharray={1}
                      strokeDashoffset={offset}
                      opacity={pathOpacity}
                    />
                  </g>
                );
              })}

              {cards.map((card, index) => {
                const geom = GEOMS[index];
                const packetIn = ramp(frame, 34 + index * 4, 18, easeOut);
                const packetOut = 1 - ramp(frame, 226, 14, easeInOut);
                const packetOpacity = packetIn * packetOut;
                if (packetOpacity <= 0.01) return null;

                const phases = [0, 1, 2, 3, 4, 5].map((tailIndex) => {
                  const head = ((frame - 28) / 92 + index * 0.13) % 1;
                  return (head - tailIndex * 0.011 + 1) % 1;
                });
                const headPhase = phases[0];
                const headVisible = Math.sin(Math.PI * headPhase);
                if (headVisible < 0.08) return null;
                const packetColor = card.done > 0.5 ? GREEN : card.active > 0.5 ? ORANGE : '#5c9d92';

                return (
                  <g key={`packet-${index}`} opacity={packetOpacity}>
                    {phases
                      .slice()
                      .reverse()
                      .map((phase, reverseIndex) => {
                        const tailIndex = phases.length - 1 - reverseIndex;
                        if (tailIndex === 0) return null;
                        const pt = geom.pointAt(phase);
                        const radius = Math.max(1.2, 5.2 * (1 - tailIndex / 7));
                        const opacity = 0.42 * (1 - tailIndex / 6);
                        return (
                          <circle
                            key={`tail-${tailIndex}`}
                            cx={pt.x}
                            cy={pt.y}
                            r={radius}
                            fill={packetColor}
                            opacity={opacity}
                          />
                        );
                      })}
                    {(() => {
                      const pt = geom.pointAt(headPhase);
                      return (
                        <g>
                          <circle cx={pt.x} cy={pt.y} r={11} fill={alpha(packetColor, 0.16)} />
                          <circle
                            cx={pt.x}
                            cy={pt.y}
                            r={5.2}
                            fill={packetColor}
                            stroke="#ffffff"
                            strokeWidth={2}
                          />
                        </g>
                      );
                    })()}
                  </g>
                );
              })}
            </svg>

            {cards.map((card, index) => {
              const appear = ramp(frame, 1 + index * 4, 12, easeOut);
              return (
                <div key={`card-${index}`} style={{ opacity: cardFade }}>
                  <SourceCard
                    x={CARD_X}
                    y={ROW_Y[index] - CARD_H / 2}
                    label={card.label}
                    status={card.status}
                    icon={card.icon}
                    appear={appear}
                    active={card.active}
                    done={card.done}
                  />
                </div>
              );
            })}

            {cards.map((card, index) => {
              const geom = GEOMS[index];
              const point = geom.pointAt(converge);
              const size =
                converge < 0.75
                  ? lerp(NODE_SIZE, 16, clamp01(converge / 0.75))
                  : lerp(16, 0, clamp01((converge - 0.75) / 0.25));
              const appear = ramp(frame, 1 + index * 4, 12, easeOut);
              const fadeAtTip = converge > 0.9 ? clamp01((1 - converge) / 0.1) : 1;
              return (
                <MovingNode
                  key={`node-${index}`}
                  point={point}
                  size={size}
                  opacity={appear * fadeAtTip}
                  icon={card.icon}
                  progress={card.progress}
                  done={card.done}
                />
              );
            })}

            <div
              style={{
                position: 'absolute',
                left: HUB_X - HUB_SIZE / 2,
                top: HUB_Y - HUB_SIZE / 2,
                width: HUB_SIZE,
                height: HUB_SIZE,
                borderRadius: '50%',
                border: `2px solid ${mixHex(ORANGE, GREEN, hubDone)}`,
                boxSizing: 'border-box',
                transform: `scale(${lerp(1, 2.25, ripple).toFixed(3)})`,
                opacity: ripple > 0 && ripple < 1 ? (1 - ripple) * 0.56 : 0,
                zIndex: 7,
              }}
            />

            <div
              style={{
                position: 'absolute',
                left: HUB_X - HUB_SIZE / 2,
                top: HUB_Y - HUB_SIZE / 2,
                width: HUB_SIZE,
                height: HUB_SIZE,
                borderRadius: '50%',
                boxSizing: 'border-box',
                background: 'linear-gradient(155deg, #ffffff 0%, #eef7f4 100%)',
                border: `3px solid ${mixHex(mixHex('#b4c8c3', ORANGE, waitPulse), GREEN_BORDER, hubDone)}`,
                boxShadow: `0 18px 40px rgba(20,67,61,${(0.18 + 0.12 * waitPulse).toFixed(3)}), inset 0 2px 0 rgba(255,255,255,0.96)`,
                opacity: hubAppear,
                transform: `scale(${hubScale.toFixed(4)})`,
                display: 'grid',
                placeItems: 'center',
                zIndex: 9,
              }}
            >
              {waitPulse > 0 ? (
                <div
                  style={{
                    position: 'absolute',
                    inset: -9,
                    borderRadius: '50%',
                    border: `2px solid ${alpha(ORANGE, 0.34)}`,
                    opacity: 0.55 + 0.45 * Math.sin((frame - 140) * 0.18),
                    transform: `scale(${(1 + 0.025 * Math.sin((frame - 140) * 0.18)).toFixed(4)})`,
                  }}
                />
              ) : null}
              <div
                style={{
                  position: 'absolute',
                  inset: 0,
                  display: 'grid',
                  placeItems: 'center',
                  opacity: 1 - hubDone,
                }}
              >
                <LockGlyph color={waitPulse > 0.5 ? ORANGE_TEXT : '#68817c'} />
              </div>
              <div
                style={{
                  position: 'absolute',
                  inset: 0,
                  display: 'grid',
                  placeItems: 'center',
                  opacity: hubDone,
                  transform: `scale(${lerp(0.68, 1, hubDone).toFixed(3)})`,
                }}
              >
                <DogLogo size={72} />
              </div>
            </div>

            <div
              style={{
                position: 'absolute',
                left: HUB_X - 390,
                top: HUB_Y + 88,
                width: 780,
                textAlign: 'center',
                zIndex: 10,
                pointerEvents: 'none',
              }}
            >
              <div
                style={{
                  position: 'absolute',
                  left: 0,
                  right: 0,
                  top: 0,
                  color: '#466d66',
                  fontSize: 32,
                  lineHeight: 1.2,
                  fontWeight: 720,
                  whiteSpace: 'nowrap',
                  opacity: branchLabelIn * (1 - ramp(frame, 130, 10, easeInOut)),
                  transform: `translateY(${((1 - branchLabelIn) * 8).toFixed(2)}px)`,
                }}
              >
                财务核算 / 采购复核 · 并行办理中
              </div>
              <div
                style={{
                  position: 'absolute',
                  left: 0,
                  right: 0,
                  top: -7,
                  display: 'flex',
                  justifyContent: 'center',
                  alignItems: 'center',
                  gap: 10,
                  color: ORANGE_TEXT,
                  fontSize: 34,
                  lineHeight: 1.2,
                  fontWeight: 780,
                  whiteSpace: 'nowrap',
                  opacity: waitLabelIn * (1 - ramp(frame, 252, 20, easeInOut)),
                  transform: `translateY(${((1 - waitLabelIn) * 8).toFixed(2)}px)`,
                }}
              >
                <LockGlyph color={ORANGE_TEXT} size={30} />
                {waitChip}
              </div>
              <div
                style={{
                  opacity: finalTextIn,
                  transform: `translateY(${((1 - finalTextIn) * 12).toFixed(2)}px)`,
                }}
              >
                <div
                  style={{
                    color: '#164f46',
                    fontSize: 54,
                    lineHeight: 1.08,
                    fontWeight: 850,
                    letterSpacing: '-0.025em',
                    whiteSpace: 'nowrap',
                  }}
                >
                  {finishLabel}
                </div>
                <div
                  style={{
                    marginTop: 12,
                    display: 'inline-flex',
                    alignItems: 'center',
                    gap: 11,
                    height: 58,
                    padding: '0 23px',
                    borderRadius: 999,
                    background: GREEN_BG,
                    border: `1px solid ${alpha(GREEN, 0.34)}`,
                    color: GREEN_TEXT,
                    fontSize: 36,
                    lineHeight: 1,
                    fontWeight: 780,
                    whiteSpace: 'nowrap',
                  }}
                >
                  <CheckGlyph color={GREEN_TEXT} size={28} />
                  {unlockedChip}
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div
        style={{
          position: 'absolute',
          left: 100,
          top: 884,
          display: 'flex',
          alignItems: 'center',
          gap: 18,
          opacity: notesIn,
          transform: `translateY(${((1 - notesIn) * 10).toFixed(2)}px)`,
          fontFamily: FONT_CN,
        }}
      >
        {[
          [noteParallelLead, noteParallel],
          [noteConditionLead, noteCondition],
        ].map(([lead, body]) => (
          <div
            key={lead}
            style={{
              height: 64,
              padding: '0 24px',
              boxSizing: 'border-box',
              borderRadius: 18,
              display: 'flex',
              alignItems: 'center',
              gap: 11,
              background: 'rgba(255,255,255,0.075)',
              border: '1px solid rgba(182,224,216,0.17)',
              color: '#c6e1dc',
              fontSize: 32,
              lineHeight: 1.2,
              fontWeight: 620,
              whiteSpace: 'nowrap',
            }}
          >
            <b style={{ color: C.gold }}>{lead}</b>
            {body}
          </div>
        ))}
      </div>
    </RootStage>
  );
};

ApprovalScene.displayName = 'ApprovalScene';
