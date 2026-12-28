import React from 'react';
import {
  AbsoluteFill,
  Img,
  staticFile,
  useCurrentFrame,
} from 'remotion';
import {
  COLORS,
  DarkStage,
  DogMark,
  EASE,
  FONT_CN,
  FONT_NUM,
  alpha,
  clamp01,
  lerp,
  ramp,
} from '../theme';

export const OUTRO_DEFAULTS = {
  wordmark: '智慧供应链',
  brandLine: 'SMART SUPPLY CHAIN MANAGEMENT SYSTEM',
  tagline: '让审批进度一目了然。',
  url: 'github.com/Xavier-Trump/smart-supply-chain-server ↗',
  byline: 'PRODUCT BY TRUMP X.',
  leftPills: '工作台,流程定义,并行审批',
  rightPills: '4 大模块,24 个入口,可视追踪',
  accent: COLORS.mint,
};

export type OutroLaunchProps = typeof OUTRO_DEFAULTS;

const FLY_EASE = EASE.fly;
const CRANE_EASE = EASE.smooth;

type FlyCard = {
  key: string;
  kind: 'image' | 'functions';
  file?: string;
  x: number;
  y: number;
  w: number;
  h: number;
  rot: number;
  dx: number;
  dy: number;
  cue: number;
  radius: number;
};

const CARDS: FlyCard[] = [
  {
    key: 'dashboard',
    kind: 'image',
    file: 'textures/live/dashboard-flow.png',
    x: 66,
    y: 126,
    w: 398,
    h: 224,
    rot: -7.2,
    dx: -470,
    dy: -90,
    cue: 4,
    radius: 18,
  },
  {
    key: 'workflow',
    kind: 'image',
    file: 'textures/live/flow-diagram.png',
    x: 1438,
    y: 132,
    w: 420,
    h: 184,
    rot: 6.1,
    dx: 470,
    dy: -80,
    cue: 9,
    radius: 18,
  },
  {
    key: 'functions',
    kind: 'functions',
    x: 82,
    y: 744,
    w: 388,
    h: 226,
    rot: 4.4,
    dx: -410,
    dy: 270,
    cue: 14,
    radius: 18,
  },
  {
    key: 'detail',
    kind: 'image',
    file: 'textures/live/detail-flow.png',
    x: 1450,
    y: 750,
    w: 390,
    h: 219.4,
    rot: -5.1,
    dx: 430,
    dy: 250,
    cue: 19,
    radius: 18,
  },
];

const LEFT_PILL_POS = [
  { left: 166, top: 518 },
  { left: 204, top: 586 },
  { left: 144, top: 654 },
];
const RIGHT_PILL_POS = [
  { right: 152, top: 518 },
  { right: 194, top: 586 },
  { right: 142, top: 654 },
];

const FunctionsMiniCard: React.FC = () => {
  const groups = [
    { label: '系统管理', count: 8, color: '#168372' },
    { label: '系统监控', count: 7, color: '#23818c' },
    { label: '系统工具', count: 1, color: '#c78927' },
    { label: '流程管理', count: 8, color: '#df7e32' },
  ];
  return (
    <div
      style={{
        width: '100%',
        height: '100%',
        boxSizing: 'border-box',
        padding: '18px 18px 16px',
        background: 'linear-gradient(155deg, #ffffff, #edf7f4)',
        fontFamily: FONT_CN,
        color: COLORS.ink,
      }}
    >
      <div style={{ display: 'flex', alignItems: 'baseline', justifyContent: 'space-between' }}>
        <div style={{ fontSize: 27, fontWeight: 840, letterSpacing: '-0.02em' }}>功能全景</div>
        <div style={{ fontFamily: FONT_NUM, fontSize: 21, fontWeight: 750, color: COLORS.teal }}>
          4 × 24
        </div>
      </div>
      <div
        style={{
          marginTop: 14,
          display: 'grid',
          gridTemplateColumns: 'repeat(4, 1fr)',
          gap: 8,
          height: 142,
        }}
      >
        {groups.map((g) => (
          <div
            key={g.label}
            style={{
              borderRadius: 11,
              border: '1px solid rgba(22,88,80,0.13)',
              background: 'rgba(255,255,255,0.82)',
              overflow: 'hidden',
              paddingTop: 6,
            }}
          >
            <div style={{ height: 5, background: g.color, margin: '-6px 0 8px' }} />
            <div
              style={{
                textAlign: 'center',
                fontSize: 17,
                lineHeight: 1.1,
                fontWeight: 800,
                whiteSpace: 'nowrap',
              }}
            >
              {g.label}
            </div>
            <div
              style={{
                margin: '7px auto 0',
                width: 52,
                height: 3,
                borderRadius: 2,
                background: alpha(g.color, 0.35),
              }}
            />
            <div style={{ display: 'grid', gap: 5, padding: '10px 10px 0' }}>
              {Array.from({ length: Math.min(g.count, 6) }, (_, i) => (
                <div
                  key={i}
                  style={{
                    height: 5,
                    width: `${70 + ((i * 13) % 23)}%`,
                    borderRadius: 3,
                    background: 'rgba(22,74,69,0.16)',
                  }}
                />
              ))}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

const DUST = Array.from({ length: 22 }, (_, i) => ({
  x: (i * 439 + 137) % 1920,
  y0: (i * 613 + 271) % 1080,
  rise: 0.25 + (i % 5) * 0.09,
  sway: 8 + (i % 4) * 4,
  phase: (i * 0.83) % (Math.PI * 2),
  size: 2.2 + (i % 3) * 0.8,
  color: i % 3 === 0 ? '#f7c43b' : '#63d8c4',
  opacity: 0.28 + ((i * 7) % 5) * 0.075,
}));

const BOKEH = Array.from({ length: 5 }, (_, i) => ({
  x: (i * 701 + 260) % 1920,
  y0: (i * 389 + 640) % 1080,
  rise: 0.5 + (i % 3) * 0.18,
  size: 14 + (i % 3) * 7,
  color: i % 2 === 0 ? 'rgba(247,196,59,0.26)' : 'rgba(99,216,196,0.22)',
}));

export const OutroLaunch: React.FC<Partial<OutroLaunchProps>> = ({
  wordmark = OUTRO_DEFAULTS.wordmark,
  brandLine = OUTRO_DEFAULTS.brandLine,
  tagline = OUTRO_DEFAULTS.tagline,
  url = OUTRO_DEFAULTS.url,
  byline = OUTRO_DEFAULTS.byline,
  leftPills = OUTRO_DEFAULTS.leftPills,
  rightPills = OUTRO_DEFAULTS.rightPills,
  accent = OUTRO_DEFAULTS.accent,
}) => {
  const frame = useCurrentFrame();
  const chars = [...wordmark];
  const leftLabels = leftPills.split(/[,，]/).map((s) => s.trim()).filter(Boolean);
  const rightLabels = rightPills.split(/[,，]/).map((s) => s.trim()).filter(Boolean);

  const craneT = ramp(frame, 0, 36, CRANE_EASE);
  const pushT = ramp(frame, 40, 118, EASE.smooth);
  const camScale = 1.04 - 0.04 * craneT + 0.018 * pushT;
  const camTilt = 2.3 * (1 - craneT);

  const sweepX = lerp(-700, 2020, ramp(frame, 2, 12, EASE.smooth));
  const sweepOpacity =
    ramp(frame, 2, 3, EASE.linear) * (1 - ramp(frame, 11, 3, EASE.linear)) * 0.12;

  const stageLight =
    ramp(frame, 52, 18, EASE.out) * (1 - 0.42 * ramp(frame, 72, 36, EASE.out));
  const recede = ramp(frame, 52, 14, EASE.out);

  const iconIn = ramp(frame, 56, 16, EASE.outStrong);
  const iconScale =
    (0.72 + 0.28 * iconIn) *
    (1 + 0.05 * ramp(frame, 70, 7, EASE.out) - 0.05 * ramp(frame, 77, 9, EASE.out));

  const rule = ramp(frame, 88, 12, EASE.outStrong);
  const ruleExt = ramp(frame, 96, 10, EASE.outStrong);
  const ruleExtFade = 1 - ramp(frame, 106, 10, EASE.out);
  const brandLineIn = ramp(frame, 94, 14, EASE.out);
  const taglineIn = ramp(frame, 98, 14, EASE.outStrong);
  const ctaIn = ramp(frame, 106, 16, EASE.fly);
  const bylineIn = ramp(frame, 118, 14, EASE.out);

  return (
    <DarkStage brightAt={{ x: 50, y: 44 }} warmAt={{ x: 12, y: 95 }}>
      <AbsoluteFill
        style={{
          background: `radial-gradient(720px 540px at 50% 43%, ${alpha(
            accent,
            0.055 + 0.05 * pushT,
          )}, transparent 73%)`,
        }}
      />
      {/* large launch light behind the center lockup */}
      <div
        style={{
          position: 'absolute',
          left: 480,
          top: 210,
          width: 960,
          height: 680,
          borderRadius: '50%',
          background:
            'radial-gradient(ellipse, rgba(36,194,168,0.23) 0%, rgba(36,194,168,0.08) 44%, rgba(247,196,59,0.03) 61%, transparent 74%)',
          opacity: stageLight,
          filter: 'blur(6px)',
        }}
      />
      <div
        style={{
          position: 'absolute',
          left: 520,
          top: 230,
          width: 880,
          height: 600,
          borderRadius: '50%',
          border: '1.5px solid rgba(121,224,206,0.22)',
          transform: 'rotate(-7deg)',
          opacity: ramp(frame, 46, 18, EASE.out) * (0.6 + 0.4 * pushT),
        }}
      />

      {/* ambient dust behind the card layer */}
      <AbsoluteFill style={{ pointerEvents: 'none', zIndex: 2 }}>
        {DUST.map((d, i) => {
          const y = (((d.y0 - frame * d.rise) % 1080) + 1080) % 1080;
          const x = d.x + Math.sin(frame * 0.018 + d.phase) * d.sway;
          const tw = 0.68 + 0.32 * Math.sin(frame * 0.18 + d.phase * 2.4);
          return (
            <div
              key={i}
              style={{
                position: 'absolute',
                left: x,
                top: y,
                width: d.size,
                height: d.size,
                borderRadius: '50%',
                background: d.color,
                opacity: d.opacity * tw,
                boxShadow: `0 0 ${d.size * 3}px ${alpha(d.color, 0.55)}`,
              }}
            />
          );
        })}
        {BOKEH.map((b, i) => {
          const y = (((b.y0 - frame * b.rise) % 1160) + 1160) % 1160 - 40;
          return (
            <div
              key={`b${i}`}
              style={{
                position: 'absolute',
                left: b.x,
                top: y,
                width: b.size,
                height: b.size,
                borderRadius: '50%',
                background: `radial-gradient(circle, ${b.color} 0%, transparent 72%)`,
                filter: 'blur(2px)',
              }}
            />
          );
        })}
      </AbsoluteFill>

      {/* slow crane + launch group */}
      <AbsoluteFill
        style={{
          transform: `perspective(1400px) rotateX(${camTilt.toFixed(
            3,
          )}deg) scale(${camScale.toFixed(4)})`,
          transformOrigin: '50% 45%',
          zIndex: 3,
        }}
      >
        {/* four evidence cards flying in from the edges */}
        {CARDS.map((card) => {
          if (frame < card.cue) return null;
          const t = ramp(frame, card.cue, 14, FLY_EASE);
          const opacity = ramp(frame, card.cue, 3, EASE.linear);
          const air = 1 - clamp01(t);
          const x = card.dx * (1 - t);
          const y = card.dy * (1 - t);
          const rot = card.rot * (0.55 + 0.45 * t) + card.rot * 1.2 * (1 - t);
          const scale = 1.12 - 0.12 * t;
          const land = ramp(frame, card.cue + 10, 3, EASE.out) * (1 - ramp(frame, card.cue + 13, 5, EASE.out));
          const finalScale = scale * (1 - 0.014 * land) * (1 - 0.012 * recede);
          const blur = air > 0.08 ? Math.min(3.2, air * 3.2) : 0;
          return (
            <div
              key={card.key}
              style={{
                position: 'absolute',
                left: card.x,
                top: card.y,
                width: card.w,
                height: card.h,
                borderRadius: card.radius,
                overflow: 'hidden',
                border: '1.5px solid rgba(255,255,255,0.38)',
                background: '#fff',
                boxShadow:
                  air > 0.05
                    ? `0 ${24 + 34 * air}px ${48 + 58 * air}px rgba(0,9,10,${(
                        0.42 +
                        0.14 * air
                      ).toFixed(3)}), 0 4px 10px rgba(0,9,10,0.28)`
                    : '0 22px 56px rgba(0,9,10,0.48), 0 4px 10px rgba(0,9,10,0.26)',
                opacity: opacity * (1 - 0.07 * recede),
                transform: `translate(${x.toFixed(2)}px, ${y.toFixed(2)}px) rotate(${rot.toFixed(
                  2,
                )}deg) scale(${finalScale.toFixed(4)})`,
                transformOrigin: '50% 50%',
                filter:
                  blur > 0.1
                    ? `blur(${blur.toFixed(2)}px) saturate(${(1 - 0.08 * recede).toFixed(3)})`
                    : `saturate(${(1 - 0.08 * recede).toFixed(3)})`,
              }}
            >
              {card.kind === 'image' ? (
                <Img
                  src={staticFile(card.file!)}
                  style={{ width: '100%', height: '100%', display: 'block', objectFit: 'cover' }}
                />
              ) : (
                <FunctionsMiniCard />
              )}
              <div
                style={{
                  position: 'absolute',
                  inset: 0,
                  borderRadius: card.radius,
                  boxShadow: 'inset 0 1px 0 rgba(255,255,255,0.7)',
                }}
              />
            </div>
          );
        })}

        {/* capability pills */}
        {leftLabels.map((label, i) => {
          const pos = LEFT_PILL_POS[Math.min(i, LEFT_PILL_POS.length - 1)];
          const cue = 24 + i * 3;
          const p = ramp(frame, cue, 12, EASE.fly);
          if (frame < cue) return null;
          return (
            <div
              key={label}
              style={{
                position: 'absolute',
                left: pos.left,
                top: pos.top,
                padding: '11px 20px',
                borderRadius: 999,
                background: 'rgba(7,36,37,0.86)',
                border: '1.5px solid rgba(119,223,206,0.34)',
                color: '#daf4ee',
                fontFamily: FONT_CN,
                fontSize: 32,
                lineHeight: 1,
                fontWeight: 690,
                whiteSpace: 'nowrap',
                boxShadow: '0 15px 32px rgba(0,8,10,0.34)',
                opacity: ramp(frame, cue, 4, EASE.linear),
                transform: `translateX(${((1 - p) * -70).toFixed(2)}px) scale(${(
                  0.86 +
                  0.14 * p
                ).toFixed(4)})`,
              }}
            >
              {label}
            </div>
          );
        })}
        {rightLabels.map((label, i) => {
          const pos = RIGHT_PILL_POS[Math.min(i, RIGHT_PILL_POS.length - 1)];
          const cue = 33 + i * 3;
          const p = ramp(frame, cue, 12, EASE.fly);
          if (frame < cue) return null;
          return (
            <div
              key={label}
              style={{
                position: 'absolute',
                right: pos.right,
                top: pos.top,
                padding: '11px 20px',
                borderRadius: 999,
                background: 'rgba(7,36,37,0.86)',
                border: '1.5px solid rgba(119,223,206,0.34)',
                color: '#daf4ee',
                fontFamily: FONT_CN,
                fontSize: 32,
                lineHeight: 1,
                fontWeight: 690,
                whiteSpace: 'nowrap',
                boxShadow: '0 15px 32px rgba(0,8,10,0.34)',
                opacity: ramp(frame, cue, 4, EASE.linear),
                transform: `translateX(${((1 - p) * 70).toFixed(2)}px) scale(${(
                  0.86 +
                  0.14 * p
                ).toFixed(4)})`,
              }}
            >
              {label}
            </div>
          );
        })}

        {/* center brand lockup */}
        <div style={{ position: 'absolute', left: 0, right: 0, top: 148, textAlign: 'center' }}>
          <div
            style={{
              width: 132,
              height: 132,
              margin: '0 auto',
              borderRadius: 38,
              display: 'grid',
              placeItems: 'center',
              background: 'linear-gradient(145deg, #ffd85c, #f2ae23)',
              boxShadow:
                '0 28px 74px rgba(0,8,10,0.5), 0 0 0 1px rgba(255,231,148,0.35), 0 0 78px rgba(247,182,52,0.25)',
              opacity: iconIn,
              transform: `translateY(${((1 - iconIn) * 26).toFixed(2)}px) scale(${iconScale.toFixed(
                4,
              )})`,
            }}
          >
            <DogMark size={104} />
          </div>

          <div
            style={{
              marginTop: 26,
              height: 120,
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              fontFamily: FONT_CN,
              fontSize: 112,
              fontWeight: 880,
              letterSpacing: '-0.045em',
              color: '#f7fbfa',
              textShadow: '0 12px 36px rgba(0,8,10,0.42)',
              whiteSpace: 'nowrap',
            }}
          >
            {chars.map((ch, i) => {
              const start = 70 + i * 1.8;
              const p = ramp(frame, start, 10, EASE.outStrong);
              return (
                <span
                  key={`${ch}-${i}`}
                  style={{
                    display: 'inline-block',
                    opacity: p,
                    transform: `translateY(${((1 - p) * 28).toFixed(
                      2,
                    )}px) scale(${(1.25 - 0.25 * p).toFixed(4)})`,
                    filter: p < 0.995 ? `blur(${((1 - p) * 8).toFixed(2)}px)` : undefined,
                  }}
                >
                  {ch}
                </span>
              );
            })}
          </div>

          <div style={{ position: 'relative', width: 240, height: 5, margin: '4px auto 0' }}>
            <div
              style={{
                position: 'absolute',
                inset: 0,
                borderRadius: 3,
                background: accent,
                transform: `scaleX(${rule.toFixed(4)})`,
                boxShadow: `0 0 18px ${alpha(accent, 0.45)}`,
              }}
            />
            {ruleExt > 0 && ruleExtFade > 0 ? (
              <>
                <div
                  style={{
                    position: 'absolute',
                    top: 2,
                    height: 1.5,
                    right: '100%',
                    width: 180 * ruleExt,
                    background: accent,
                    opacity: ruleExtFade * 0.55,
                  }}
                />
                <div
                  style={{
                    position: 'absolute',
                    top: 2,
                    height: 1.5,
                    left: '100%',
                    width: 180 * ruleExt,
                    background: accent,
                    opacity: ruleExtFade * 0.55,
                  }}
                />
              </>
            ) : null}
          </div>

          <div
            style={{
              marginTop: 16,
              fontFamily: FONT_NUM,
              fontSize: 32,
              lineHeight: 1,
              fontWeight: 650,
              letterSpacing: '0.18em',
              color: '#8bdccc',
              opacity: brandLineIn,
              transform: `translateY(${((1 - brandLineIn) * 10).toFixed(2)}px)`,
            }}
          >
            {brandLine}
          </div>

          <div
            style={{
              marginTop: 24,
              fontFamily: FONT_CN,
              fontSize: 39,
              lineHeight: 1.1,
              fontWeight: 730,
              letterSpacing: '0.06em',
              color: '#f4fbfa',
              opacity: taglineIn,
              transform: `translateY(${((1 - taglineIn) * 14).toFixed(2)}px)`,
            }}
          >
            {tagline}
          </div>

          <div
            style={{
              marginTop: 28,
              display: 'inline-flex',
              alignItems: 'center',
              padding: '15px 31px',
              borderRadius: 999,
              background: 'rgba(17,125,111,0.82)',
              border: `1.5px solid ${alpha(accent, 0.68)}`,
              boxShadow: `0 18px 44px rgba(0,9,10,0.36), 0 0 34px ${alpha(
                accent,
                0.28,
              )}`,
              color: '#f3fffc',
              fontFamily: FONT_NUM,
              fontSize: 32,
              lineHeight: 1,
              fontWeight: 640,
              letterSpacing: '0.015em',
              whiteSpace: 'nowrap',
              opacity: clamp01(ctaIn * 1.2),
              transform: `translateY(${((1 - ctaIn) * 16).toFixed(2)}px) scale(${(
                0.86 +
                0.14 * ctaIn
              ).toFixed(4)})`,
            }}
          >
            {url}
          </div>

          <div
            style={{
              marginTop: 27,
              fontFamily: FONT_NUM,
              fontSize: 32,
              lineHeight: 1,
              fontWeight: 600,
              letterSpacing: '0.22em',
              color: 'rgba(189,225,218,0.58)',
              opacity: bylineIn,
              transform: `translateY(${((1 - bylineIn) * 8).toFixed(2)}px)`,
            }}
          >
            {byline}
          </div>
        </div>
      </AbsoluteFill>

      {/* single opening light sweep */}
      {sweepOpacity > 0.002 ? (
        <AbsoluteFill style={{ pointerEvents: 'none', mixBlendMode: 'overlay', zIndex: 5 }}>
          <div
            style={{
              position: 'absolute',
              top: 0,
              bottom: 0,
              left: sweepX - 310,
              width: 620,
              background:
                'linear-gradient(90deg, rgba(219,255,246,0), rgba(219,255,246,1) 50%, rgba(219,255,246,0))',
              opacity: sweepOpacity,
            }}
          />
        </AbsoluteFill>
      ) : null}
    </DarkStage>
  );
};

OutroLaunch.displayName = 'OutroLaunch';
