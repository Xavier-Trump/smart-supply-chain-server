import React from 'react';
import {
  AbsoluteFill,
  Img,
  interpolate,
  staticFile,
  useCurrentFrame,
} from 'remotion';
import {
  BrandLockup,
  CLAMP,
  COLORS,
  DarkStage,
  DogMark,
  EASE,
  FONT_CN,
  FONT_NUM,
  TopMeta,
  alpha,
  clamp01,
  ramp,
  softShadow,
} from '../theme';

export const OPENING_DEFAULTS = {
  eyebrow: 'WORKBENCH · 流程工作台',
  headlineLead: '让每一笔采购',
  headlineAccent: '都有迹可循。',
  subLead: '从申请发起到并行审批，',
  subTail: '进度与记录全程可视。',
  chipsText: '工作台,流程定义,并行审批,数据可视',
  accent: COLORS.mint,
};

export type OpeningHeroProps = typeof OPENING_DEFAULTS;

const CARD_LEFT = 914;
const CARD_TOP = 206;
const CARD_W = 900;
const CARD_H = 506.25;
const CARD_RADIUS = 24;

const RiseLine: React.FC<{
  text: string;
  start: number;
  color: string;
  delay?: number;
}> = ({ text, start, color, delay = 0 }) => {
  const frame = useCurrentFrame();
  const p = ramp(frame, start + delay, 28, EASE.outStrong);
  return (
    <div style={{ overflow: 'hidden', paddingBottom: 6 }}>
      <div
        style={{
          transform: `translateY(${((1 - p) * 92).toFixed(2)}px)`,
          opacity: clamp01(p * 1.35),
          color,
          whiteSpace: 'nowrap',
        }}
      >
        {text}
      </div>
    </div>
  );
};

export const OpeningHero: React.FC<Partial<OpeningHeroProps>> = ({
  eyebrow = OPENING_DEFAULTS.eyebrow,
  headlineLead = OPENING_DEFAULTS.headlineLead,
  headlineAccent = OPENING_DEFAULTS.headlineAccent,
  subLead = OPENING_DEFAULTS.subLead,
  subTail = OPENING_DEFAULTS.subTail,
  chipsText = OPENING_DEFAULTS.chipsText,
  accent = OPENING_DEFAULTS.accent,
}) => {
  const frame = useCurrentFrame();
  const chips = chipsText
    .split(/[,，]/)
    .map((item) => item.trim())
    .filter(Boolean);

  // The lamp pushes on with a brief dip, like a stage breaker.
  const lamp = interpolate(
    frame,
    [1, 4, 5, 8],
    [0, 1, 0.64, 1],
    CLAMP,
  );
  const lock = ramp(frame, 34, 16, EASE.smooth);
  const poolX = interpolate(
    frame,
    [8, 12, 18, 22, 28, 34, 58],
    [34, 34, 72, 72, 46, 46, 67],
    { ...CLAMP, easing: EASE.smooth },
  );
  const poolY = interpolate(
    frame,
    [8, 12, 18, 22, 28, 34, 58],
    [36, 36, 42, 42, 60, 60, 45],
    { ...CLAMP, easing: EASE.smooth },
  );

  const enter = ramp(frame, 4, 26, EASE.outStrong);
  const rise = ramp(frame, 56, 12, EASE.snap);
  const reseat = ramp(frame, 126, 20, EASE.smooth);
  const lift = rise * (1 - reseat);
  const landed = frame >= 146;
  const landBounce = ramp(frame, 144, 3, EASE.out) * (1 - ramp(frame, 147, 5, EASE.out));

  const hoverBob = Math.sin(((frame - 68) / 40) * Math.PI * 2) * 4.5 * lift;
  const cardTranslateX = (1 - enter) * 64;
  const cardTranslateY = (1 - enter) * 42 - 18 * lift + hoverBob;
  const cardRotY = (1 - enter) * 11 - 7 + 4.5 * lift;
  const cardRotX = (1 - enter) * 2.5 + 2 - 1.1 * lift;
  const cardScale =
    0.93 + 0.07 * enter + 0.025 * lift - 0.005 * landBounce;
  const cardZ = 88 * lift + hoverBob * 1.5;

  const beam1 = ramp(frame, 68, 14, EASE.linear);
  const beam2 = ramp(frame, 88, 19, EASE.swift);
  const beam1On = frame >= 67 && frame <= 83;
  const beam2On = frame >= 87 && frame <= 108;
  const beamOpacity = beam1On ? 1 : beam2On ? 0.66 : 0;
  const beamProgress = beam1On ? beam1 : beam2;

  const rimIn = ramp(frame, 34, 16, EASE.out);

  const headerIn = ramp(frame, 6, 18, EASE.out);
  const metaIn = ramp(frame, 12, 18, EASE.out);
  const eyebrowIn = ramp(frame, 12, 18, EASE.out);
  const subIn = ramp(frame, 58, 22, EASE.out);

  const glowX = interpolate(lock, [0, 1], [poolX, 67]);
  const glowY = interpolate(lock, [0, 1], [poolY, 45]);

  return (
    <DarkStage brightAt={{ x: 67, y: 45 }} warmAt={{ x: 11, y: 94 }}>
      {/* soft stage spot behind the hero screenshot */}
      <AbsoluteFill
        style={{
          background: `radial-gradient(520px 370px at ${glowX}% ${glowY}%, ${alpha(
            accent,
            0.22,
          )} 0%, rgba(34,169,145,0.09) 42%, rgba(0,0,0,0) 74%)`,
          opacity: lamp,
          pointerEvents: 'none',
        }}
      />
      {/* moving theatrical vignette before spotlight locks */}
      <AbsoluteFill
        style={{
          background: `radial-gradient(620px 460px at ${poolX}% ${poolY}%, rgba(2,15,16,0) 0%, rgba(2,15,16,0.12) 34%, rgba(2,15,16,0.68) 72%, rgba(2,15,16,0.93) 100%)`,
          opacity: lamp * (1 - 0.62 * lock),
          pointerEvents: 'none',
        }}
      />
      {/* faint orbital rings */}
      <div
        style={{
          position: 'absolute',
          left: 760,
          top: 108,
          width: 1210,
          height: 700,
          borderRadius: '50%',
          border: '1.5px solid rgba(120,222,204,0.13)',
          transform: 'rotate(-9deg)',
          opacity: ramp(frame, 8, 24, EASE.out),
        }}
      />
      <div
        style={{
          position: 'absolute',
          left: 850,
          top: 148,
          width: 1020,
          height: 610,
          borderRadius: '50%',
          border: '1px solid rgba(120,222,204,0.10)',
          transform: 'rotate(-4deg)',
          opacity: ramp(frame, 12, 24, EASE.out),
        }}
      />

      <div style={{ opacity: headerIn }}>
        <BrandLockup tone="dark" />
      </div>
      <div style={{ opacity: metaIn }}>
        <TopMeta tone="dark">SMART SUPPLY CHAIN · PRODUCT FILM</TopMeta>
      </div>

      {/* Copy block */}
      <div style={{ position: 'absolute', left: 98, top: 292, width: 770 }}>
        <div
          style={{
            fontFamily: FONT_NUM,
            fontSize: 25,
            lineHeight: 1,
            fontWeight: 650,
            letterSpacing: '0.22em',
            color: accent,
            opacity: eyebrowIn,
            transform: `translateY(${((1 - eyebrowIn) * 14).toFixed(2)}px)`,
          }}
        >
          {eyebrow}
        </div>
        <div
          style={{
            marginTop: 28,
            fontFamily: FONT_CN,
            fontSize: 96,
            lineHeight: 1.13,
            fontWeight: 860,
            letterSpacing: '-0.045em',
            textShadow: '0 12px 34px rgba(0,9,10,0.25)',
          }}
        >
          <RiseLine text={headlineLead} start={18} color="#f7fbfa" />
          <RiseLine text={headlineAccent} start={34} color={accent} />
        </div>
        <div
          style={{
            marginTop: 28,
            fontFamily: FONT_CN,
            fontSize: 32,
            lineHeight: 1.5,
            fontWeight: 500,
            color: COLORS.mutedDark,
            opacity: subIn,
            transform: `translateY(${((1 - subIn) * 16).toFixed(2)}px)`,
            whiteSpace: 'nowrap',
          }}
        >
          {subLead}
          <br />
          {subTail}
        </div>
        <div style={{ marginTop: 36, display: 'flex', gap: 14 }}>
          {chips.map((chip, i) => {
            const p = ramp(frame, 70 + i * 6, 18, EASE.outStrong);
            return (
              <div
                key={chip}
                style={{
                  padding: '13px 23px',
                  borderRadius: 999,
                  fontSize: 32,
                  lineHeight: 1,
                  fontWeight: 650,
                  color: '#d7efea',
                  background: 'rgba(255,255,255,0.065)',
                  border: '1.5px solid rgba(158,223,211,0.24)',
                  boxShadow: 'inset 0 1px 0 rgba(255,255,255,0.08)',
                  opacity: p,
                  transform: `translateY(${((1 - p) * 14).toFixed(2)}px) scale(${(
                    0.94 +
                    0.06 * p
                  ).toFixed(4)})`,
                  whiteSpace: 'nowrap',
                }}
              >
                {chip}
              </div>
            );
          })}
        </div>
      </div>

      {/* Hero production screenshot */}
      <div
        style={{
          position: 'absolute',
          left: CARD_LEFT,
          top: CARD_TOP,
          width: CARD_W,
          height: CARD_H,
          opacity: enter,
          perspective: 1800,
          transformStyle: 'preserve-3d',
          pointerEvents: 'none',
        }}
      >
        <div
          style={{
            position: 'absolute',
            inset: 0,
            borderRadius: CARD_RADIUS,
            overflow: 'hidden',
            background: COLORS.deep2,
            border: '2px solid rgba(255,255,255,0.26)',
            boxShadow: landed
              ? `0 34px 90px rgba(0,10,12,0.55), 0 0 0 1px rgba(255,255,255,0.06)`
              : `0 ${34 + 32 * lift}px ${88 + 68 * lift}px rgba(0,10,12,${(
                  0.5 +
                  0.16 * lift
                ).toFixed(3)}), 0 0 0 1px rgba(255,255,255,0.06)`,
            transform: `translate3d(${cardTranslateX.toFixed(2)}px, ${cardTranslateY.toFixed(
              2,
            )}px, ${cardZ.toFixed(2)}px) rotateY(${cardRotY.toFixed(
              3,
            )}deg) rotateX(${cardRotX.toFixed(3)}deg) scale(${cardScale.toFixed(4)})`,
            transformOrigin: '50% 50%',
            filter: !landed && lift > 0.25 ? `drop-shadow(0 10px 20px rgba(0,10,11,0.25))` : undefined,
          }}
        >
          <Img
            src={staticFile('textures/live/dashboard-flow.png')}
            style={{ position: 'absolute', inset: 0, width: '100%', height: '100%', display: 'block' }}
          />
          {/* hover lighting */}
          <div
            style={{
              position: 'absolute',
              inset: 0,
              background:
                'linear-gradient(200deg, rgba(216,255,248,0.22), rgba(255,255,255,0) 42%, rgba(2,18,18,0.14) 100%)',
              opacity: lift,
            }}
          />
          <div
            style={{
              position: 'absolute',
              inset: 0,
              borderRadius: CARD_RADIUS,
              boxShadow: `inset 0 0 0 1.5px rgba(193,246,236,${(
                0.22 +
                0.48 * rimIn * (0.5 + 0.5 * lift)
              ).toFixed(3)})`,
            }}
          />
        </div>

        {/* one-shot rim sweeps */}
        {beamOpacity > 0 ? (
          <svg
            width={CARD_W + 6}
            height={CARD_H + 6}
            viewBox={`0 0 ${CARD_W + 6} ${CARD_H + 6}`}
            style={{
              position: 'absolute',
              left: -3,
              top: -3,
              overflow: 'visible',
              opacity: beamOpacity,
              transform: `translate3d(${cardTranslateX.toFixed(2)}px, ${cardTranslateY.toFixed(
                2,
              )}px, ${cardZ.toFixed(2)}px) rotateY(${cardRotY.toFixed(
                3,
              )}deg) rotateX(${cardRotX.toFixed(3)}deg) scale(${cardScale.toFixed(4)})`,
              transformOrigin: '50% 50%',
              filter: `drop-shadow(0 0 7px ${alpha(accent, 0.9)}) drop-shadow(0 0 18px rgba(221,255,247,0.65))`,
              pointerEvents: 'none',
            }}
          >
            <rect
              x={3}
              y={3}
              width={CARD_W}
              height={CARD_H}
              rx={CARD_RADIUS}
              fill="none"
              stroke={accent}
              strokeWidth={beam1On ? 5 : 3.5}
              strokeLinecap="round"
              pathLength={1}
              strokeDasharray="0.15 1"
              strokeDashoffset={-beamProgress}
            />
            <rect
              x={3}
              y={3}
              width={CARD_W}
              height={CARD_H}
              rx={CARD_RADIUS}
              fill="none"
              stroke="#f1fffc"
              strokeWidth={beam1On ? 2.5 : 1.7}
              strokeLinecap="round"
              pathLength={1}
              strokeDasharray="0.15 1"
              strokeDashoffset={-beamProgress}
            />
          </svg>
        ) : null}

        {/* landing halo */}
        {frame >= 142 && frame < 170 ? (
          <div
            style={{
              position: 'absolute',
              inset: -1,
              borderRadius: CARD_RADIUS + 1,
              border: `2px solid ${alpha(COLORS.gold, (1 - ramp(frame, 146, 22, EASE.out)) * 0.75)}`,
              boxShadow: `0 0 28px ${alpha(COLORS.gold, (1 - ramp(frame, 146, 22, EASE.out)) * 0.38)}`,
              pointerEvents: 'none',
            }}
          />
        ) : null}
      </div>

      {/* top-right small status card */}
      <div
        style={{
          position: 'absolute',
          right: 68,
          top: 136,
          padding: '12px 20px',
          borderRadius: 999,
          display: 'flex',
          alignItems: 'center',
          gap: 12,
          background: 'rgba(5,32,33,0.72)',
          border: '1px solid rgba(130,222,206,0.25)',
          backdropFilter: 'blur(10px)',
          boxShadow: '0 12px 26px rgba(0,8,9,0.28)',
          opacity: ramp(frame, 66, 18, EASE.out),
          transform: `translateY(${((1 - ramp(frame, 66, 18, EASE.out)) * -10).toFixed(2)}px)`,
          zIndex: 6,
        }}
      >
        <span
          style={{
            width: 10,
            height: 10,
            borderRadius: '50%',
            background: COLORS.mint,
            boxShadow: `0 0 12px ${COLORS.mint}`,
          }}
        />
        <span style={{ fontSize: 28, fontWeight: 700, color: '#dff5f0', letterSpacing: '0.03em' }}>
          DEMO WORKBENCH
        </span>
      </div>
    </DarkStage>
  );
};

OpeningHero.displayName = 'OpeningHero';
