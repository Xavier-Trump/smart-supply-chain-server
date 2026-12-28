import React from 'react';
import { Easing, useCurrentFrame } from 'remotion';
import {
  BrandLockup,
  COLORS,
  DogMark,
  EASE,
  FONT_CN,
  FONT_NUM,
  LightStage,
  TopMeta,
  alpha,
  clamp01,
  lerp,
  mixHex,
  ramp,
  softShadow,
} from '../theme';

export const APPROVAL_DEFAULTS = {
  eyebrow: 'PARALLEL GATEWAY · 并行审批',
  headlineLead: '同级全部通过',
  headlineAccent: '才继续放行。',
  subtitle: '财务核算与采购复核同时推进，全部通过后汇合。',
  requestLabel: '采购申请',
  departmentLabel: '部门审批',
  financeLabel: '财务核算',
  purchaseLabel: '采购复核',
  finishLabel: '审批完成',
  lockedChip: '等待采购复核 · 1 / 2',
  mergingChip: '全部通过 · 汇合中',
  unlockedChip: '全部通过 · 汇合放行',
  finalNote: '同级部门全部通过 · 流程继续',
  accent: COLORS.teal,
};

export type ApprovalConvergeProps = typeof APPROVAL_DEFAULTS;

type Pt = { x: number; y: number };
type CubicSpec = { p0: Pt; p1: Pt; p2: Pt; p3: Pt };
type IconKind = 'request' | 'department' | 'finance' | 'purchase';

const CARD_X = 96;
const CARD_W = 430;
const CARD_H = 92;
const ROW_Y = [410, 512, 614, 716];
const NODE_X = CARD_X + CARD_W;
const HUB_X = 1390;
const HUB_Y = 610;
const HUB_DIAM = 158;
const PAN_DISTANCE = HUB_X - 960;
const NODE_SIZE = 50;

const GREEN = '#168372';
const GREEN_DARK = '#0f665c';
const GREEN_BG = '#e8f7f3';
const ORANGE = '#df7d32';
const ORANGE_DARK = '#96501a';
const ORANGE_BG = '#fff2e6';
const NEUTRAL = '#8ba6a1';
const NEUTRAL_BORDER = '#cfdfdb';
const NEUTRAL_TEXT = '#617d78';

const cubicPoint = (s: CubicSpec, u: number): Pt => {
  const v = 1 - u;
  return {
    x:
      v * v * v * s.p0.x +
      3 * v * v * u * s.p1.x +
      3 * v * u * u * s.p2.x +
      u * u * u * s.p3.x,
    y:
      v * v * v * s.p0.y +
      3 * v * v * u * s.p1.y +
      3 * v * u * u * s.p2.y +
      u * u * u * s.p3.y,
  };
};

const makeGeom = (startY: number) => {
  const spec: CubicSpec = {
    p0: { x: NODE_X, y: startY },
    p1: { x: 770, y: startY },
    p2: { x: 1010, y: HUB_Y },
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
    const s0 = cumulative[index - 1];
    const s1 = cumulative[index];
    const within = s1 > s0 ? (target - s0) / (s1 - s0) : 0;
    return cubicPoint(spec, (index - 1 + within) / samples);
  };
  return {
    spec,
    d: `M ${spec.p0.x} ${spec.p0.y} C ${spec.p1.x} ${spec.p1.y}, ${spec.p2.x} ${spec.p2.y}, ${spec.p3.x} ${spec.p3.y}`,
    pointAt,
  };
};

const GEOMS = ROW_Y.map((y) => makeGeom(y + CARD_H / 2));

const SourceIcon: React.FC<{ kind: IconKind; color: string }> = ({ kind, color }) => {
  const p = {
    fill: 'none',
    stroke: color,
    strokeWidth: 1.9,
    strokeLinecap: 'round' as const,
    strokeLinejoin: 'round' as const,
  };
  return (
    <svg width={27} height={27} viewBox="0 0 24 24">
      {kind === 'request' && (
        <>
          <path d="M6.5 3.5h7.2l3.8 3.8v13.2h-11z" {...p} />
          <path d="M13.5 3.8V7.6h3.7M9 11.5h6M9 15h4.8" {...p} />
        </>
      )}
      {kind === 'department' && (
        <>
          <path d="M4.5 20V8.2h7V20M11.5 20V4.5h8V20M3 20.2h18" {...p} />
          <path d="M7.2 11.3h1.6M7.2 15h1.6M14.2 8h2.6M14.2 11.7h2.6M14.2 15.4h2" {...p} />
        </>
      )}
      {kind === 'finance' && (
        <>
          <circle cx={12} cy={12} r={8.2} {...p} />
          <path d="M8.5 8.2 12 12.2l3.5-4M12 12.2v5.2M8.8 13.4h6.4M8.8 16.1h6.4" {...p} />
        </>
      )}
      {kind === 'purchase' && (
        <>
          <path d="M4 8.2 12 4.2l8 4-8 4Z" {...p} />
          <path d="M4 8.4v8.1l8 4v-8.2M20 8.4v8.1l-8 4" {...p} />
        </>
      )}
    </svg>
  );
};

const CheckGlyph: React.FC<{ color: string; size?: number }> = ({ color, size = 22 }) => (
  <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke={color} strokeWidth={2.5}>
    <path d="M5.6 12.4l4.2 4.2 8.4-9" strokeLinecap="round" strokeLinejoin="round" />
  </svg>
);

const LockGlyph: React.FC<{ color: string; size?: number }> = ({ color, size = 24 }) => (
  <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke={color} strokeWidth={2}>
    <rect x={5.2} y={10.3} width={13.6} height={9.8} rx={2.2} />
    <path d="M8.2 10.3V8a3.8 3.8 0 0 1 7.6 0v2.3" strokeLinecap="round" />
    <circle cx={12} cy={14.9} r={1.15} fill={color} stroke="none" />
  </svg>
);

type SourceState = {
  label: string;
  icon: IconKind;
  status: string;
  appear: number;
  active: number;
  done: number;
};

const SourceCard: React.FC<{ state: SourceState; y: number }> = ({ state, y }) => {
  const { appear, active, done } = state;
  const neutralToActive = mixHex('#ffffff', ORANGE_BG, active * (1 - done));
  const bg = mixHex(neutralToActive, GREEN_BG, done);
  const border = mixHex(mixHex(NEUTRAL_BORDER, ORANGE, active * (1 - done)), GREEN, done);
  const iconBg = mixHex(mixHex('#edf4f2', ORANGE, active * (1 - done)), GREEN, done);
  const iconColor = mixHex(mixHex('#66817c', '#ffffff', active), '#ffffff', done);
  const statusColor = mixHex(
    mixHex(NEUTRAL_TEXT, ORANGE_DARK, active * (1 - done)),
    GREEN_DARK,
    done,
  );
  return (
    <div
      style={{
        position: 'absolute',
        left: CARD_X,
        top: y,
        width: CARD_W,
        height: CARD_H,
        boxSizing: 'border-box',
        padding: '0 18px 0 16px',
        borderRadius: 22,
        display: 'flex',
        alignItems: 'center',
        gap: 14,
        background: bg,
        border: `2.5px solid ${border}`,
        boxShadow: `0 13px 30px rgba(17,69,62,${(0.07 + 0.06 * done + 0.05 * active).toFixed(
          3,
        )})`,
        opacity: appear,
        transform: `translateX(${((1 - appear) * -20).toFixed(2)}px) scale(${(
          0.97 +
          0.03 * appear +
          0.008 * active * (1 - done)
        ).toFixed(4)})`,
        transformOrigin: '0 50%',
        zIndex: 6,
        fontFamily: FONT_CN,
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
        }}
      >
        <SourceIcon kind={state.icon} color={iconColor} />
      </div>
      <div style={{ flex: 1, minWidth: 0 }}>
        <div
          style={{
            fontSize: 36,
            lineHeight: 1.06,
            fontWeight: 820,
            letterSpacing: '-0.015em',
            color: '#163f3a',
            whiteSpace: 'nowrap',
          }}
        >
          {state.label}
        </div>
        <div
          style={{
            marginTop: 5,
            display: 'flex',
            alignItems: 'center',
            gap: 9,
            fontSize: 32,
            lineHeight: 1,
            fontWeight: 720,
            color: statusColor,
            whiteSpace: 'nowrap',
          }}
        >
          <span
            style={{
              width: 12,
              height: 12,
              borderRadius: '50%',
              background: border,
              flex: '0 0 12px',
            }}
          />
          {state.status}
        </div>
      </div>
    </div>
  );
};

export const ApprovalConverge: React.FC<Partial<ApprovalConvergeProps>> = ({
  eyebrow = APPROVAL_DEFAULTS.eyebrow,
  headlineLead = APPROVAL_DEFAULTS.headlineLead,
  headlineAccent = APPROVAL_DEFAULTS.headlineAccent,
  subtitle = APPROVAL_DEFAULTS.subtitle,
  requestLabel = APPROVAL_DEFAULTS.requestLabel,
  departmentLabel = APPROVAL_DEFAULTS.departmentLabel,
  financeLabel = APPROVAL_DEFAULTS.financeLabel,
  purchaseLabel = APPROVAL_DEFAULTS.purchaseLabel,
  finishLabel = APPROVAL_DEFAULTS.finishLabel,
  lockedChip = APPROVAL_DEFAULTS.lockedChip,
  mergingChip = APPROVAL_DEFAULTS.mergingChip,
  unlockedChip = APPROVAL_DEFAULTS.unlockedChip,
  finalNote = APPROVAL_DEFAULTS.finalNote,
  accent = APPROVAL_DEFAULTS.accent,
}) => {
  const frame = useCurrentFrame();

  const headerIn = ramp(frame, 0, 18, EASE.outStrong);
  const eyebrowIn = ramp(frame, 2, 16, EASE.out);
  const subIn = ramp(frame, 18, 18, EASE.out);

  const requestDone = ramp(frame, 8, 10, EASE.out);
  const departmentDone = ramp(frame, 20, 12, EASE.out);
  const branchActive = ramp(frame, 26, 14, EASE.smooth);
  const financeProgress = ramp(frame, 26, 36, EASE.smooth);
  const purchaseProgress = 0.42 * ramp(frame, 30, 50, EASE.smooth) + 0.58 * ramp(frame, 76, 26, EASE.smooth);
  const financeDone = ramp(frame, 62, 10, EASE.out);
  const purchaseDone = ramp(frame, 102, 10, EASE.out);

  const converge = ramp(frame, 106, 48, Easing.inOut(Easing.cubic));
  const erase = ramp(frame, 154, 16, EASE.out);
  const pan = ramp(frame, 154, 28, EASE.smooth);
  const hubAppear = ramp(frame, 16, 22, EASE.outStrong);
  const unlocked = ramp(frame, 154, 12, EASE.outStrong);
  const ripple = ramp(frame, 154, 22, EASE.out);
  const finalTextIn = ramp(frame, 168, 16, EASE.outStrong);

  const hubPulse =
    1 +
    0.1 * ramp(frame, 154, 8, EASE.out) -
    0.1 * ramp(frame, 162, 10, EASE.out);
  const hubScale = lerp(0.7, 1, hubAppear) * hubPulse;
  const cardFade = 1 - ramp(converge, 0.04, 0.22);
  const waitActive = financeDone * (1 - purchaseDone);
  const mergingActive = purchaseDone * (1 - unlocked);

  const state: SourceState[] = [
    {
      label: requestLabel,
      icon: 'request',
      status: requestDone > 0.55 ? '已提交' : '待提交',
      appear: ramp(frame, 2, 12, EASE.out),
      active: 1 - requestDone,
      done: requestDone,
    },
    {
      label: departmentLabel,
      icon: 'department',
      status: departmentDone > 0.55 ? '已通过' : departmentDone > 0.02 ? '部门审批中' : '待审批',
      appear: ramp(frame, 6, 12, EASE.out),
      active: ramp(frame, 8, 10, EASE.out) * (1 - departmentDone),
      done: departmentDone,
    },
    {
      label: financeLabel,
      icon: 'finance',
      status: financeDone > 0.55 ? '预算复核已通过' : branchActive > 0.5 ? '预算复核中' : '待核算',
      appear: ramp(frame, 10, 12, EASE.out),
      active: branchActive * (1 - financeDone),
      done: financeDone,
    },
    {
      label: purchaseLabel,
      icon: 'purchase',
      status: purchaseDone > 0.55 ? '设备复核已通过' : branchActive > 0.5 ? '设备复核中' : '待复核',
      appear: ramp(frame, 14, 12, EASE.out),
      active: branchActive * (1 - purchaseDone),
      done: purchaseDone,
    },
  ];

  const hubChipText =
    unlocked > 0.55
      ? unlockedChip
      : purchaseDone > 0.55
        ? mergingChip
        : waitActive > 0.55
          ? lockedChip
          : '并行办理中';
  const hubWarmMix = clamp01(waitActive + 0.48 * mergingActive);
  const hubCoolMix = clamp01(0.58 * mergingActive + unlocked);
  const hubChipColor = mixHex(
    mixHex('#6c8681', ORANGE_DARK, hubWarmMix),
    GREEN_DARK,
    hubCoolMix,
  );
  const hubChipBg = mixHex(
    mixHex('#f3f7f6', ORANGE_BG, hubWarmMix),
    GREEN_BG,
    hubCoolMix,
  );
  const hubChipBorder = mixHex(
    mixHex('#d2e0dc', ORANGE, hubWarmMix),
    GREEN,
    hubCoolMix,
  );
  const ringProgress = 0.5 * financeDone + 0.5 * purchaseDone;
  const ringColor = purchaseDone > 0.55 ? GREEN : mixHex('#ccdcd8', ORANGE, financeDone);

  return (
    <LightStage glowAt={{ x: 72, y: 36 }} warmAt={{ x: 10, y: 92 }}>
      <div style={{ opacity: headerIn }}>
        <BrandLockup tone="light" />
        <TopMeta tone="light">03 / PARALLEL APPROVAL · 并行审批</TopMeta>
      </div>

      <div style={{ position: 'absolute', left: 96, top: 142 }} >
        <div
          style={{
            fontFamily: FONT_NUM,
            fontSize: 25,
            lineHeight: 1,
            fontWeight: 650,
            letterSpacing: '0.2em',
            color: accent,
            opacity: eyebrowIn,
          }}
        >
          {eyebrow}
        </div>
        <div
          style={{
            marginTop: 16,
            fontFamily: FONT_CN,
            fontSize: 64,
            lineHeight: 1.08,
            fontWeight: 860,
            letterSpacing: '-0.045em',
            whiteSpace: 'nowrap',
          }}
        >
          <div style={{ color: COLORS.ink }}>{headlineLead}</div>
          <div style={{ color: accent }}>{headlineAccent}</div>
        </div>
        <div
          style={{
            marginTop: 14,
            fontFamily: FONT_CN,
            fontSize: 32,
            lineHeight: 1.4,
            fontWeight: 520,
            color: COLORS.muted,
            opacity: subIn,
            transform: `translateY(${((1 - subIn) * 12).toFixed(2)}px)`,
            whiteSpace: 'nowrap',
          }}
        >
          {subtitle}
        </div>
      </div>

      {/* diagram layer pans left to centre the final badge */}
      <div
        style={{
          position: 'absolute',
          inset: 0,
          transform: `translateX(${(-PAN_DISTANCE * pan).toFixed(2)}px)`,
        }}
      >
        <div style={{ opacity: cardFade }}>
          {state.map((item, i) => (
            <SourceCard key={item.label} state={item} y={ROW_Y[i]} />
          ))}
        </div>

        <svg
          width={1920}
          height={1080}
          viewBox="0 0 1920 1080"
          style={{ position: 'absolute', inset: 0, overflow: 'visible', zIndex: 3 }}
        >
          <defs>
            <linearGradient id="approvalCurveGradient" x1={NODE_X} y1="0" x2={HUB_X} y2="0" gradientUnits="userSpaceOnUse">
              <stop offset="0" stopColor="#b8ccc7" />
              <stop offset="0.52" stopColor="#6c9d95" />
              <stop offset="1" stopColor="#1d7f72" />
            </linearGradient>
          </defs>

          {GEOMS.map((geom, i) => {
            const draw = ramp(frame, 18 + i * 4, 30, EASE.out);
            const offset = erase > 0 ? -erase : 1 - draw;
            const opacity = draw * (1 - 0.96 * clamp01(erase));
            const activeColor = i >= 2 ? ORANGE : GREEN;
            const stroke = mixHex(
              mixHex('#9bb4ae', activeColor, state[i].active * (1 - state[i].done)),
              GREEN,
              state[i].done,
            );
            return (
              <g key={i} opacity={opacity}>
                <path
                  d={geom.d}
                  fill="none"
                  stroke="#aec7c1"
                  strokeWidth={3.5}
                  strokeLinecap="round"
                  strokeDasharray="8 13"
                  opacity={0.26}
                />
                <path
                  d={geom.d}
                  fill="none"
                  stroke={stroke}
                  strokeWidth={5.4}
                  strokeLinecap="round"
                  pathLength={1}
                  strokeDasharray={1}
                  strokeDashoffset={offset}
                />
              </g>
            );
          })}

          {/* packet stream along curves while work is in progress */}
          {GEOMS.map((geom, i) => {
            const packetIn = ramp(frame, 24, 16, EASE.out);
            const packetOut = 1 - ramp(frame, 90, 18, EASE.out);
            const o = packetIn * packetOut;
            if (o < 0.02) return null;
            const cycle = ((frame - 20) / 84 + i * 0.13) % 1;
            const headVis = Math.sin(Math.PI * cycle);
            if (headVis < 0.06) return null;
            const color = state[i].done > 0.5 ? GREEN : state[i].active > 0.45 ? ORANGE : '#60a096';
            const tail = Array.from({ length: 6 }, (_, j) => (cycle - (j + 1) * 0.012 + 1) % 1);
            return (
              <g key={`p${i}`} opacity={o}>
                {tail
                  .slice()
                  .reverse()
                  .map((phase, reverseIdx) => {
                    const j = tail.length - reverseIdx;
                    const pt = geom.pointAt(phase);
                    return (
                      <circle
                        key={j}
                        cx={pt.x}
                        cy={pt.y}
                        r={Math.max(1.5, 5 * (1 - j / 7))}
                        fill={color}
                        opacity={0.34 * (1 - j / 6)}
                      />
                    );
                  })}
                {(() => {
                  const pt = geom.pointAt(cycle);
                  return (
                    <>
                      <circle cx={pt.x} cy={pt.y} r={12} fill={alpha(color, 0.16)} />
                      <circle cx={pt.x} cy={pt.y} r={5.3} fill={color} stroke="#fff" strokeWidth={2} />
                    </>
                  );
                })()}
              </g>
            );
          })}

          {/* nodes travelling along true curve while converging */}
          {frame >= 106 && frame <= 156
            ? GEOMS.map((geom, i) => {
                const pt = geom.pointAt(converge);
                const size =
                  converge < 0.75
                    ? lerp(converge / 0.75, NODE_SIZE, 18)
                    : lerp((converge - 0.75) / 0.25, 18, 0);
                if (size <= 0.15) return null;
                const color = mixHex('#607c77', GREEN_DARK, clamp01(converge));
                const visual = Math.max(0.1, size);
                return (
                  <g key={`m${i}`} transform={`translate(${pt.x - visual / 2} ${pt.y - visual / 2})`}>
                    <rect
                      width={visual}
                      height={visual}
                      rx={visual * 0.33}
                      fill="#fff"
                      stroke={GREEN}
                      strokeWidth={2}
                    />
                    <g transform={`translate(${visual * 0.22} ${visual * 0.22}) scale(${Math.max(
                      0.1,
                      visual / NODE_SIZE,
                    )})`}>
                      {converge > 0.86 ? (
                        <CheckGlyph color={GREEN_DARK} size={27} />
                      ) : (
                        <SourceIcon
                          kind={['request', 'department', 'finance', 'purchase'][i] as IconKind}
                          color={color}
                        />
                      )}
                    </g>
                  </g>
                );
              })
            : null}
        </svg>

        {/* hub badge */}
        <div
          style={{
            position: 'absolute',
            left: HUB_X - HUB_DIAM / 2,
            top: HUB_Y - HUB_DIAM / 2,
            width: HUB_DIAM,
            height: HUB_DIAM,
            borderRadius: '50%',
            background: 'linear-gradient(180deg,#ffffff 0%,#f4faf8 100%)',
            border: `2px solid ${mixHex('#d0e0dc', GREEN, unlocked)}`,
            boxShadow: `0 24px 58px rgba(13,87,77,${(0.16 + 0.1 * unlocked).toFixed(
              3,
            )}), 0 0 0 10px ${alpha(mixHex('#8aaba5', GREEN, unlocked), 0.07 + 0.07 * unlocked)}`,
            display: 'grid',
            placeItems: 'center',
            opacity: hubAppear,
            transform: `scale(${hubScale.toFixed(4)})`,
            zIndex: 10,
          }}
        >
          <svg
            width={HUB_DIAM + 30}
            height={HUB_DIAM + 30}
            viewBox={`0 0 ${HUB_DIAM + 30} ${HUB_DIAM + 30}`}
            style={{ position: 'absolute', left: -15, top: -15, overflow: 'visible', transform: 'rotate(-90deg)' }}
          >
            <circle
              cx={(HUB_DIAM + 30) / 2}
              cy={(HUB_DIAM + 30) / 2}
              r={HUB_DIAM / 2 + 9}
              fill="none"
              stroke="#dbe9e6"
              strokeWidth={6}
            />
            <circle
              cx={(HUB_DIAM + 30) / 2}
              cy={(HUB_DIAM + 30) / 2}
              r={HUB_DIAM / 2 + 9}
              fill="none"
              stroke={unlocked > 0.5 ? GREEN : ringColor}
              strokeWidth={6}
              strokeLinecap="round"
              pathLength={1}
              strokeDasharray={1}
              strokeDashoffset={1 - ringProgress}
            />
          </svg>
          <div
            style={{
              width: 108,
              height: 108,
              borderRadius: 31,
              display: 'grid',
              placeItems: 'center',
              background: 'linear-gradient(145deg, #ffd85a, #f2ad21)',
              boxShadow: 'inset 0 2px 0 rgba(255,255,255,0.55), 0 10px 24px rgba(160,100,10,0.22)',
            }}
          >
            <DogMark size={82} />
          </div>
          <div
            style={{
              position: 'absolute',
              right: 2,
              bottom: 6,
              width: 40,
              height: 40,
              borderRadius: '50%',
              background: mixHex(ORANGE, GREEN, unlocked),
              display: 'grid',
              placeItems: 'center',
              border: '3px solid #fff',
              boxShadow: '0 5px 12px rgba(15,66,59,0.2)',
            }}
          >
            {unlocked > 0.5 ? <CheckGlyph color="#fff" size={22} /> : <LockGlyph color="#fff" size={21} />}
          </div>
        </div>

        {/* one-shot receive ripple */}
        {ripple > 0 && ripple < 1 ? (
          <div
            style={{
              position: 'absolute',
              left: HUB_X - lerp(ripple, 82, 165),
              top: HUB_Y - lerp(ripple, 82, 165),
              width: lerp(ripple, 164, 330),
              height: lerp(ripple, 164, 330),
              borderRadius: '50%',
              border: `${lerp(ripple, 3, 0.7).toFixed(2)}px solid ${alpha(GREEN, 0.6 * (1 - ripple))}`,
              zIndex: 9,
            }}
          />
        ) : null}

        {/* status chip under hub */}
        <div
          style={{
            position: 'absolute',
            left: HUB_X - 220,
            top: HUB_Y + 102,
            width: 440,
            height: 62,
            borderRadius: 999,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            gap: 12,
            background: hubChipBg,
            border: `2px solid ${hubChipBorder}`,
            color: hubChipColor,
            fontFamily: FONT_CN,
            fontSize: 32,
            fontWeight: 760,
            letterSpacing: '0.015em',
            whiteSpace: 'nowrap',
            opacity: hubAppear,
            transform: `scale(${(0.9 + 0.1 * hubAppear + 0.03 * unlocked).toFixed(4)})`,
            boxShadow: `0 12px 28px rgba(17,74,66,${(0.06 + 0.05 * unlocked).toFixed(3)})`,
            zIndex: 11,
          }}
        >
          <span
            style={{
              width: 11,
              height: 11,
              borderRadius: '50%',
              background: hubChipColor,
            }}
          />
          {hubChipText}
        </div>

        {/* final completion copy, centred after pan */}
        <div
          style={{
            position: 'absolute',
            left: HUB_X - 350,
            width: 700,
            top: HUB_Y + 186,
            textAlign: 'center',
            opacity: finalTextIn,
            transform: `translateY(${((1 - finalTextIn) * 14).toFixed(2)}px)`,
            fontFamily: FONT_CN,
            zIndex: 12,
          }}
        >
          <div
            style={{
              fontSize: 58,
              lineHeight: 1.05,
              fontWeight: 860,
              letterSpacing: '-0.035em',
              color: COLORS.ink,
              whiteSpace: 'nowrap',
            }}
          >
            {finishLabel}
          </div>
          <div
            style={{
              marginTop: 11,
              fontSize: 32,
              lineHeight: 1.25,
              fontWeight: 560,
              color: COLORS.muted,
              whiteSpace: 'nowrap',
            }}
          >
            {finalNote}
          </div>
        </div>
      </div>
    </LightStage>
  );
};

ApprovalConverge.displayName = 'ApprovalConverge';
