import React from 'react';
import { AbsoluteFill, Easing, useCurrentFrame } from 'remotion';
import {
  BrandLockup,
  COLORS,
  EASE,
  FONT_CN,
  FONT_MONO,
  FONT_NUM,
  LightStage,
  TopMeta,
  alpha,
  clamp01,
  ramp,
  softShadow,
} from '../theme';

export const REQUEST_DEFAULTS = {
  eyebrow: 'REQUEST · 申请发起',
  headlineLead: '一张申请，',
  headlineAccent: '进入流程。',
  requestNo: 'PO-20261229-016',
  location: '华东仓',
  descriptor: '仓储设备补充',
  itemTitle: '手持式条码扫描器',
  quantityValue: '16 台',
  budgetValue: '¥ 12,800',
  caption: '华东仓 · 16 台扫码器 · 预算 ¥12,800',
  accent: COLORS.teal,
};

export type RequestEmbedProps = typeof REQUEST_DEFAULTS;

const CARD = { left: 100, top: 280, width: 1720, height: 584 };
const ROW_X = 512;
const ROW_W = 1166;
const ROW_H = 108;
const ROW_GAP = 14;
const ROW_TOP = 54;
const CUES = [14, 32, 49, 65];
const FLY = 12;
const FLY_EASE = Easing.bezier(0.5, 0, 0.8, 0.75);

type RowIconKind = 'id' | 'item' | 'qty' | 'budget';

const RowIcon: React.FC<{ kind: RowIconKind; color: string }> = ({ kind, color }) => {
  const p = {
    fill: 'none',
    stroke: color,
    strokeWidth: 1.9,
    strokeLinecap: 'round' as const,
    strokeLinejoin: 'round' as const,
  };
  return (
    <svg width={30} height={30} viewBox="0 0 24 24">
      {kind === 'id' && (
        <>
          <rect x={4} y={5} width={16} height={14} rx={3} {...p} />
          <path d="M8 10h8M8 14h5" {...p} />
        </>
      )}
      {kind === 'item' && (
        <>
          <path d="M4.5 8.5 12 5l7.5 3.5L12 12Z" {...p} />
          <path d="M4.5 8.7v7.1L12 19.2l7.5-3.4V8.7M12 12v7" {...p} />
        </>
      )}
      {kind === 'qty' && (
        <>
          <rect x={4} y={4} width={6} height={6} rx={1.2} {...p} />
          <rect x={14} y={4} width={6} height={6} rx={1.2} {...p} />
          <rect x={4} y={14} width={6} height={6} rx={1.2} {...p} />
          <rect x={14} y={14} width={6} height={6} rx={1.2} {...p} />
        </>
      )}
      {kind === 'budget' && (
        <>
          <circle cx={12} cy={12} r={8.2} {...p} />
          <path d="M8.5 8.2 12 12.2l3.5-4M12 12.2v5.2M8.8 13.4h6.4M8.8 16.1h6.4" {...p} />
        </>
      )}
    </svg>
  );
};

const RequestMark: React.FC = () => (
  <div
    style={{
      width: 64,
      height: 64,
      borderRadius: 18,
      background: 'rgba(99,216,196,0.12)',
      border: '1.5px solid rgba(126,231,212,0.26)',
      display: 'grid',
      placeItems: 'center',
    }}
  >
    <svg width={34} height={34} viewBox="0 0 24 24" fill="none" stroke="#a7eee0" strokeWidth={1.9}>
      <path d="M6.5 3.5h7.2l3.8 3.8v13.2h-11z" strokeLinejoin="round" />
      <path d="M13.5 3.8V7.6h3.7M9 11.5h6M9 15h4.8" strokeLinecap="round" />
    </svg>
  </div>
);

export const RequestEmbed: React.FC<Partial<RequestEmbedProps>> = ({
  eyebrow = REQUEST_DEFAULTS.eyebrow,
  headlineLead = REQUEST_DEFAULTS.headlineLead,
  headlineAccent = REQUEST_DEFAULTS.headlineAccent,
  requestNo = REQUEST_DEFAULTS.requestNo,
  location = REQUEST_DEFAULTS.location,
  descriptor = REQUEST_DEFAULTS.descriptor,
  itemTitle = REQUEST_DEFAULTS.itemTitle,
  quantityValue = REQUEST_DEFAULTS.quantityValue,
  budgetValue = REQUEST_DEFAULTS.budgetValue,
  caption = REQUEST_DEFAULTS.caption,
  accent = REQUEST_DEFAULTS.accent,
}) => {
  const frame = useCurrentFrame();
  const rows = [
    { label: '申请编号', value: requestNo, icon: 'id' as const, color: COLORS.ink, valueFont: FONT_MONO },
    { label: '采购事项', value: itemTitle, icon: 'item' as const, color: COLORS.ink, valueFont: FONT_CN },
    { label: '采购数量', value: quantityValue, icon: 'qty' as const, color: COLORS.tealDeep, valueFont: FONT_NUM },
    { label: '预算金额', value: budgetValue, icon: 'budget' as const, color: '#c96520', valueFont: FONT_NUM },
  ];

  const headerIn = ramp(frame, 0, 18, EASE.out);
  const titleLead = ramp(frame, 2, 22, EASE.outStrong);
  const titleAccent = ramp(frame, 10, 22, EASE.outStrong);
  const cardIn = ramp(frame, 0, 22, EASE.outStrong);
  const captionIn = ramp(frame, 78, 18, EASE.outStrong);
  const leftIn = ramp(frame, 6, 20, EASE.outStrong);

  return (
    <LightStage glowAt={{ x: 86, y: 12 }} warmAt={{ x: 9, y: 90 }}>
      <div style={{ opacity: headerIn, transform: 'translateZ(0)' }}>
        <BrandLockup tone="light" />
        <TopMeta tone="light">01 / REQUEST CAPTURE · 申请发起</TopMeta>
      </div>

      {/* headline */}
      <div style={{ position: 'absolute', left: 100, top: 142 }}>
        <div
          style={{
            fontFamily: FONT_NUM,
            fontSize: 24,
            lineHeight: 1,
            fontWeight: 650,
            letterSpacing: '0.2em',
            color: accent,
            opacity: ramp(frame, 2, 14, EASE.out),
          }}
        >
          {eyebrow}
        </div>
        <div
          style={{
            marginTop: 18,
            display: 'flex',
            gap: 4,
            fontFamily: FONT_CN,
            fontSize: 66,
            lineHeight: 1.06,
            fontWeight: 850,
            letterSpacing: '-0.04em',
            whiteSpace: 'nowrap',
          }}
        >
          <span
            style={{
              color: COLORS.ink,
              opacity: titleLead,
              transform: `translateY(${((1 - titleLead) * 22).toFixed(2)}px)`,
            }}
          >
            {headlineLead}
          </span>
          <span
            style={{
              color: accent,
              opacity: titleAccent,
              transform: `translateY(${((1 - titleAccent) * 22).toFixed(2)}px)`,
            }}
          >
            {headlineAccent}
          </span>
        </div>
      </div>

      {/* main request board */}
      <div
        style={{
          position: 'absolute',
          left: CARD.left,
          top: CARD.top,
          width: CARD.width,
          height: CARD.height,
          borderRadius: 30,
          background: 'linear-gradient(145deg, rgba(255,255,255,0.98), rgba(244,251,248,0.96))',
          border: '1.5px solid rgba(25,101,92,0.14)',
          boxShadow: '0 32px 78px rgba(24,86,78,0.14), 0 6px 18px rgba(24,86,78,0.08)',
          opacity: cardIn,
          transform: `translateY(${((1 - cardIn) * 24).toFixed(2)}px) scale(${(
            0.978 +
            0.022 * cardIn
          ).toFixed(4)})`,
          transformOrigin: '50% 44%',
          overflow: 'hidden',
        }}
      >
        {/* left request summary */}
        <div
          style={{
            position: 'absolute',
            left: 34,
            top: 34,
            width: 422,
            height: CARD.height - 68,
            borderRadius: 24,
            padding: '34px 34px',
            boxSizing: 'border-box',
            background: [
              'radial-gradient(360px 240px at 85% 15%, rgba(45,181,158,0.24), transparent 72%)',
              'linear-gradient(155deg, #0e3a39 0%, #092b2c 58%, #071f20 100%)',
            ].join(','),
            color: '#f4fbfa',
            overflow: 'hidden',
            opacity: leftIn,
            transform: `translateX(${((1 - leftIn) * -18).toFixed(2)}px)`,
            boxShadow: '0 18px 42px rgba(4,35,34,0.26)',
          }}
        >
          <div
            style={{
              position: 'absolute',
              left: -120,
              top: 200,
              width: 440,
              height: 440,
              borderRadius: '50%',
              border: '1px solid rgba(126,231,212,0.13)',
            }}
          />
          <div
            style={{
              position: 'absolute',
              left: -60,
              top: 260,
              width: 320,
              height: 320,
              borderRadius: '50%',
              border: '1px solid rgba(126,231,212,0.1)',
            }}
          />
          <div style={{ display: 'flex', alignItems: 'center', gap: 16 }}>
            <RequestMark />
            <div>
              <div style={{ fontSize: 32, fontWeight: 780, lineHeight: 1.1 }}>采购申请</div>
              <div
                style={{
                  marginTop: 7,
                  fontFamily: FONT_MONO,
                  fontSize: 28,
                  color: '#8bdccc',
                  letterSpacing: '0.04em',
                }}
              >
                {requestNo}
              </div>
            </div>
          </div>

          <div style={{ marginTop: 66 }}>
            <div style={{ fontSize: 32, color: '#8ebeb5', letterSpacing: '0.06em' }}>申请部门</div>
            <div
              style={{
                marginTop: 12,
                fontSize: 62,
                lineHeight: 1,
                fontWeight: 850,
                letterSpacing: '-0.03em',
              }}
            >
              {location}
            </div>
            <div style={{ marginTop: 16, fontSize: 32, color: '#b7d9d2' }}>{descriptor}</div>
          </div>

          <div
            style={{
              position: 'absolute',
              left: 34,
              bottom: 34,
              display: 'inline-flex',
              alignItems: 'center',
              gap: 12,
              padding: '12px 20px',
              borderRadius: 999,
              background: 'rgba(104,219,199,0.12)',
              border: '1px solid rgba(125,230,211,0.25)',
              fontSize: 32,
              fontWeight: 650,
              color: '#a7eee0',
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
            已提交 · 进入审批
          </div>
        </div>

        {/* empty slots + flying fields */}
        <div style={{ position: 'absolute', left: ROW_X, top: ROW_TOP, width: ROW_W, height: 480 }}>
          {rows.map((row, i) => {
            const y = i * (ROW_H + ROW_GAP);
            return (
              <div
                key={`slot-${i}`}
                style={{
                  position: 'absolute',
                  left: 0,
                  top: y,
                  width: ROW_W,
                  height: ROW_H,
                  borderRadius: 19,
                  border: '1.5px dashed rgba(36,122,110,0.21)',
                  background: 'rgba(226,243,238,0.34)',
                  opacity: ramp(frame, 2 + i * 2, 14, EASE.out),
                }}
              />
            );
          })}

          {rows.map((row, i) => {
            const cue = CUES[i];
            const land = cue + FLY;
            const y = i * (ROW_H + ROW_GAP);

            if (frame < cue) return null;
            const raw = clamp01((frame - cue) / FLY);
            const progress = FLY_EASE(raw);
            const air = 1 - progress;
            const appear = ramp(frame, cue, 3, EASE.linear);
            const rideScale =
              frame < land
                ? 1.06 - 0.065 * progress
                : 0.995 + 0.005 * ramp(frame, land, 4, EASE.out);
            const settlePress =
              frame >= land && frame < land + 5
                ? 1 - 0.008 * Math.sin((clamp01((frame - land) / 5) * Math.PI))
                : 1;
            const opacity = appear * (1 - (frame >= land + 5 ? 0 : 0));
            const blur = frame < land ? Math.min(2.7, 40 * (1 - progress) * 0.08) : 0;
            const seamSpread = ramp(frame, land, 5, EASE.out);
            const seamOpacity = frame >= land ? 1 - ramp(frame, land + 2, 7, EASE.out) : 0;
            const border = alpha(accent, 0.16 + 0.3 * ramp(frame, land, 3, EASE.out) * (1 - ramp(frame, land + 5, 10, EASE.out)));

            return (
              <React.Fragment key={`row-${i}`}>
                {frame >= land && frame < land + 9 ? (
                  <div
                    style={{
                      position: 'absolute',
                      left: 16 + (ROW_W - 32 - (ROW_W - 32) * seamSpread) / 2,
                      top: y + ROW_H - 2,
                      width: (ROW_W - 32) * seamSpread,
                      height: 3,
                      borderRadius: 2,
                      background: `linear-gradient(90deg, ${alpha(accent, 0)}, ${accent} 22%, #8de8d8 50%, ${accent} 78%, ${alpha(accent, 0)})`,
                      boxShadow: `0 0 11px ${alpha(accent, 0.56)}`,
                      opacity: seamOpacity,
                      zIndex: 6,
                    }}
                  />
                ) : null}
                <div
                  style={{
                    position: 'absolute',
                    left: 0,
                    top: y,
                    width: ROW_W,
                    height: ROW_H,
                    borderRadius: 19,
                    boxSizing: 'border-box',
                    display: 'flex',
                    alignItems: 'center',
                    gap: 18,
                    padding: '0 28px 0 22px',
                    background: 'linear-gradient(180deg, #ffffff 0%, #f9fdfc 100%)',
                    border: `1.5px solid ${border || '#d7e8e3'}`,
                    boxShadow:
                      frame < land
                        ? `0 ${13 + 24 * air}px ${24 + 44 * air}px rgba(24,85,77,${(
                            0.08 +
                            0.19 * air
                          ).toFixed(3)}), inset 0 1px 0 #ffffff`
                        : `0 10px 24px rgba(24,85,77,0.08), inset 0 1px 0 #ffffff`,
                    opacity,
                    transform: `perspective(900px) translateY(${(-128 * air).toFixed(
                      2,
                    )}px) rotateX(${(19 * air).toFixed(2)}deg) scale(${(
                      rideScale * settlePress
                    ).toFixed(4)})`,
                    transformOrigin: '50% 50%',
                    filter: blur > 0.3 ? `blur(${blur.toFixed(2)}px)` : undefined,
                    zIndex: 4,
                    overflow: 'hidden',
                  }}
                >
                  <div
                    style={{
                      width: 50,
                      height: 50,
                      borderRadius: 15,
                      background: i === 3 ? '#fff1e4' : alpha(accent, 0.085),
                      display: 'grid',
                      placeItems: 'center',
                      flex: '0 0 50px',
                    }}
                  >
                    <RowIcon kind={row.icon} color={i === 3 ? '#cb6823' : accent} />
                  </div>
                  <div style={{ minWidth: 0, flex: 1 }}>
                    <div
                      style={{
                        fontFamily: FONT_CN,
                        fontSize: 32,
                        lineHeight: 1,
                        fontWeight: 650,
                        color: COLORS.muted,
                        letterSpacing: '0.06em',
                      }}
                    >
                      {row.label}
                    </div>
                    <div
                      style={{
                        marginTop: 8,
                        fontFamily: row.valueFont,
                        fontSize: 43,
                        lineHeight: 1,
                        fontWeight: 780,
                        color: row.color,
                        letterSpacing: row.icon === 'budget' ? '0.01em' : '-0.015em',
                        whiteSpace: 'nowrap',
                      }}
                    >
                      {row.value}
                    </div>
                  </div>
                  <div
                    style={{
                      width: 12,
                      height: 12,
                      borderRadius: '50%',
                      background: i === 3 ? COLORS.orange : accent,
                      opacity: 0.75,
                    }}
                  />
                </div>
              </React.Fragment>
            );
          })}
        </div>
      </div>

      {/* bottom caption pill */}
      <div
        style={{
          position: 'absolute',
          left: 0,
          right: 0,
          top: 914,
          display: 'flex',
          justifyContent: 'center',
          opacity: captionIn,
          transform: `translateY(${((1 - captionIn) * 18).toFixed(2)}px) scale(${(
            0.96 +
            0.04 * captionIn
          ).toFixed(4)})`,
        }}
      >
        <div
          style={{
            height: 68,
            padding: '0 30px',
            borderRadius: 999,
            display: 'flex',
            alignItems: 'center',
            gap: 15,
            background: COLORS.ink,
            border: '1.5px solid rgba(255,255,255,0.14)',
            boxShadow: softShadow(16, 0.28),
            color: '#f7fbfa',
            fontFamily: FONT_CN,
            fontSize: 34,
            fontWeight: 720,
            letterSpacing: '0.01em',
            whiteSpace: 'nowrap',
          }}
        >
          <span
            style={{
              width: 11,
              height: 11,
              borderRadius: '50%',
              background: COLORS.mint,
              boxShadow: `0 0 14px ${alpha(COLORS.mint, 0.9)}`,
            }}
          />
          {caption}
        </div>
      </div>
    </LightStage>
  );
};

RequestEmbed.displayName = 'RequestEmbed';
