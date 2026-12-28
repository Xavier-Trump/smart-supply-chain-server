import React from 'react';
import { AbsoluteFill, Easing, interpolate, useCurrentFrame } from 'remotion';
import {
  C,
  CLAMP,
  DogLogo,
  FONT_CN,
  FONT_NUM,
  StageBackdrop,
  alpha,
  easeInOut,
  easeOut,
  ramp,
  range,
} from '../theme';
import { RequestCard } from '../components/RequestCard';

export const REQUEST_SCENE_DEFAULTS = {
  brandName: '智慧供应链',
  requestNo: 'REQ · 016',
  location: '华东仓 · 采购申请',
  itemTitle: '16 台手持式条码扫描器',
  quantityLabel: '采购数量',
  quantityValue: '16 台',
  budgetLabel: '预算金额',
  budgetValue: '¥ 12,800',
  tag: '仓储设备补充 · 采购申请待追踪',
  sideLine1: '一笔申请',
  sideLine2: '如何走到审批终点？',
  requestInk: C.ink,
  requestAccent: C.teal,
  requestHighlight: C.goldDeep,
};

export type RequestSceneProps = typeof REQUEST_SCENE_DEFAULTS;

const CARD_X = 386;
const CARD_Y = 292;
const CARD_W = 1120;
const CARD_H = 520;
const CARD_R = 34;
const LIFT_START = 52;
const LIFT_END = 64;
const RESEAT_START = 122;
const LAND = 142;

export const RequestScene: React.FC<Partial<RequestSceneProps>> = ({
  brandName = REQUEST_SCENE_DEFAULTS.brandName,
  requestNo = REQUEST_SCENE_DEFAULTS.requestNo,
  location = REQUEST_SCENE_DEFAULTS.location,
  itemTitle = REQUEST_SCENE_DEFAULTS.itemTitle,
  quantityLabel = REQUEST_SCENE_DEFAULTS.quantityLabel,
  quantityValue = REQUEST_SCENE_DEFAULTS.quantityValue,
  budgetLabel = REQUEST_SCENE_DEFAULTS.budgetLabel,
  budgetValue = REQUEST_SCENE_DEFAULTS.budgetValue,
  tag = REQUEST_SCENE_DEFAULTS.tag,
  sideLine1 = REQUEST_SCENE_DEFAULTS.sideLine1,
  sideLine2 = REQUEST_SCENE_DEFAULTS.sideLine2,
  requestInk = REQUEST_SCENE_DEFAULTS.requestInk,
  requestAccent = REQUEST_SCENE_DEFAULTS.requestAccent,
  requestHighlight = REQUEST_SCENE_DEFAULTS.requestHighlight,
}) => {
  const frame = useCurrentFrame();

  // 舞台灯推闸：0→亮→短回闪→稳。
  const lamp = interpolate(frame, [2, 5, 7, 11], [0, 1, 0.68, 1], CLAMP);
  const headerIn = ramp(frame, 5, 16, easeOut);
  const spotX = interpolate(frame, [0, 10, 24, 36, 46], [25, 25, 42, 50, 50], {
    ...CLAMP,
    easing: easeInOut,
  });
  const spotY = interpolate(frame, [0, 10, 24, 36, 46], [38, 38, 35, 46, 46], {
    ...CLAMP,
    easing: easeInOut,
  });

  const lockIn = ramp(frame, 22, 24, easeOut);
  const lockStroke = ramp(frame, 30, 16, easeOut);
  const lockStrokeOpacity = 1 - ramp(frame, 46, 12, easeOut);
  const scan = ramp(frame, 32, 22, easeInOut);
  const scanOpacity = Math.sin(Math.PI * scan) * 0.62;

  const rise = interpolate(frame, [LIFT_START, LIFT_END], [0, 1], {
    ...CLAMP,
    easing: Easing.bezier(0.2, 1.25, 0.3, 1),
  });
  const reseat = interpolate(frame, [RESEAT_START, LAND], [0, 1], {
    ...CLAMP,
    easing: Easing.bezier(0.4, 0, 0.3, 1.05),
  });
  const lift = rise * (1 - reseat);
  const bob = Math.sin(((frame - LIFT_END) / 40) * Math.PI * 2) * 4.2 * lift;
  const press = interpolate(frame, [LAND - 5, LAND - 1, LAND], [1, 0.992, 1], CLAMP);

  const lap1 = ramp(frame, 76, 20, easeInOut);
  const lap1On = frame >= 74 && frame <= 98;
  const lap2 = ramp(frame, 98, 20, easeOut);
  const lap2On = frame >= 96 && frame <= 120;
  const beamTrail = 1 - ramp(frame, 116, 14, easeOut);

  const noteIn = ramp(frame, 66, 16, easeOut);
  const cardEnterY = (1 - lockIn) * 36 - 12 * lift + bob;
  const cardScale = (0.94 + 0.06 * lockIn + 0.022 * lift) * press;
  const blur = (1 - lockIn) * 7;
  const rotateX = 2.8 * lift;
  const rotateY = -2.5 * lift;
  const settled = frame >= LAND;
  const cardTransform = settled
    ? 'none'
    : `translateY(${cardEnterY.toFixed(2)}px) scale(${cardScale.toFixed(4)}) rotateX(${rotateX.toFixed(3)}deg) rotateY(${rotateY.toFixed(3)}deg)`;

  const cardShadow = [
    `0 ${(32 + 22 * lift).toFixed(1)}px ${(110 + 44 * lift).toFixed(1)}px rgba(0,10,12,${(0.46 + 0.12 * lift).toFixed(3)})`,
    `0 0 0 1px rgba(64,156,139,${(0.14 + 0.2 * lockIn).toFixed(3)})`,
    `0 0 ${(42 * lift).toFixed(1)}px rgba(247,196,59,${(0.22 * lift).toFixed(3)})`,
    'inset 0 2px 0 #fff',
  ].join(', ');

  const beam = (
    <>
      {lockStroke > 0.001 && lockStrokeOpacity > 0.001 ? (
        <svg
          width={CARD_W + 12}
          height={CARD_H + 12}
          viewBox={`0 0 ${CARD_W + 12} ${CARD_H + 12}`}
          style={{
            position: 'absolute',
            left: -6,
            top: -6,
            overflow: 'visible',
            pointerEvents: 'none',
            opacity: lockStrokeOpacity,
            filter: `drop-shadow(0 0 8px ${alpha(C.gold, 0.7)})`,
          }}
        >
          <rect
            x={6}
            y={6}
            width={CARD_W}
            height={CARD_H}
            rx={CARD_R}
            fill="none"
            stroke={C.gold}
            strokeWidth={3.5}
            strokeLinecap="round"
            pathLength={1}
            strokeDasharray={1}
            strokeDashoffset={1 - lockStroke}
          />
        </svg>
      ) : null}

      {(lap1On || lap2On) && lift > 0.25 ? (
        <svg
          width={CARD_W + 12}
          height={CARD_H + 12}
          viewBox={`0 0 ${CARD_W + 12} ${CARD_H + 12}`}
          style={{
            position: 'absolute',
            left: -6,
            top: -6,
            overflow: 'visible',
            pointerEvents: 'none',
            opacity: lap1On ? 1 : 0.72,
            filter: `drop-shadow(0 0 7px ${alpha(C.gold, 0.9)}) drop-shadow(0 0 20px rgba(255,239,202,0.58))`,
          }}
        >
          <rect
            x={6}
            y={6}
            width={CARD_W}
            height={CARD_H}
            rx={CARD_R}
            fill="none"
            stroke={C.gold}
            strokeWidth={lap1On ? 5.5 : 4}
            strokeLinecap="round"
            pathLength={1}
            strokeDasharray="0.17 1"
            strokeDashoffset={-(lap1On ? lap1 : lap2)}
          />
          <rect
            x={6}
            y={6}
            width={CARD_W}
            height={CARD_H}
            rx={CARD_R}
            fill="none"
            stroke="#fff8e8"
            strokeWidth={lap1On ? 2.3 : 1.7}
            strokeLinecap="round"
            pathLength={1}
            strokeDasharray="0.17 1"
            strokeDashoffset={-(lap1On ? lap1 : lap2)}
          />
        </svg>
      ) : null}

      {beamTrail > 0.01 ? (
        <div
          style={{
            position: 'absolute',
            inset: -5,
            borderRadius: CARD_R + 5,
            border: `1.5px solid ${alpha(C.gold, 0.8 * beamTrail)}`,
            pointerEvents: 'none',
          }}
        />
      ) : null}
    </>
  );

  return (
    <StageBackdrop warm brightAt={{ x: 54, y: 46 }}>
      {/* 体积光与移动光池 */}
      <AbsoluteFill style={{ pointerEvents: 'none' }}>
        <div
          style={{
            position: 'absolute',
            left: 250,
            top: -130,
            width: 1420,
            height: 980,
            clipPath: 'polygon(43% 0%, 58% 0%, 78% 100%, 23% 100%)',
            background:
              'linear-gradient(180deg, rgba(166,242,226,0.16) 0%, rgba(96,211,190,0.08) 48%, rgba(96,211,190,0) 100%)',
            filter: 'blur(24px)',
            opacity: lamp * 0.72,
          }}
        />
        <div
          style={{
            position: 'absolute',
            left: 290,
            top: 174,
            width: 1360,
            height: 760,
            borderRadius: '50%',
            background:
              'radial-gradient(ellipse at 50% 48%, rgba(113,239,215,0.22), rgba(26,153,135,0.10) 48%, rgba(0,0,0,0) 72%)',
            filter: 'blur(14px)',
            opacity: lamp * (0.72 + 0.28 * lockIn),
            transform: `translateX(${interpolate(frame, [10, 40], [-140, 20], CLAMP).toFixed(1)}px) scale(${(1 + 0.035 * lift).toFixed(4)})`,
          }}
        />
      </AbsoluteFill>

      <AbsoluteFill
        style={{
          pointerEvents: 'none',
          background: `radial-gradient(760px 620px at ${spotX.toFixed(2)}% ${spotY.toFixed(2)}%, rgba(5,23,24,0) 0%, rgba(5,23,24,0.04) 32%, rgba(5,23,24,0.56) 67%, rgba(5,23,24,0.86) 100%)`,
          opacity: lamp,
        }}
      />
      <AbsoluteFill
        style={{
          pointerEvents: 'none',
          background: 'rgba(4,19,20,1)',
          opacity: (1 - lamp) * 0.9,
        }}
      />

      {/* 顶部品牌区 */}
      <div
        style={{
          position: 'absolute',
          left: 104,
          top: 70,
          display: 'flex',
          alignItems: 'center',
          gap: 22,
          opacity: headerIn,
          transform: `translateY(${((1 - headerIn) * -10).toFixed(2)}px)`,
          fontFamily: FONT_CN,
        }}
      >
        <div
          style={{
            width: 90,
            height: 90,
            boxSizing: 'border-box',
            borderRadius: 24,
            background: C.gold,
            padding: 10,
            boxShadow: '0 16px 40px rgba(0,0,0,0.25)',
          }}
        >
          <DogLogo size={70} />
        </div>
        <div>
          <div
            style={{
              color: '#f8fbfa',
              fontSize: 32,
              lineHeight: 1.1,
              fontWeight: 850,
              letterSpacing: '0.04em',
              whiteSpace: 'nowrap',
            }}
          >
            {brandName}
          </div>
        </div>
      </div>

      <div
        style={{
          position: 'absolute',
          right: 112,
          top: 78,
          textAlign: 'right',
          color: '#86b8af',
          lineHeight: 1.2,
          opacity: headerIn,
          transform: `translateY(${((1 - headerIn) * -10).toFixed(2)}px)`,
          fontFamily: FONT_CN,
        }}
      >
        <div
          style={{
            color: C.gold,
            fontSize: 34,
            lineHeight: 1.1,
            fontWeight: 800,
            letterSpacing: '0.08em',
            marginBottom: 8,
            fontFamily: FONT_NUM,
          }}
        >
          {requestNo}
        </div>
      </div>

      {/* 主卡及锁光/扫描光束 */}
      <div
        style={{
          position: 'absolute',
          inset: 0,
          perspective: 1800,
          perspectiveOrigin: '960px 540px',
          pointerEvents: 'none',
        }}
      >
        <div
          style={{
            position: 'absolute',
            left: CARD_X,
            top: CARD_Y,
            width: CARD_W,
            height: CARD_H,
            transformOrigin: '50% 50%',
            transform: cardTransform,
            opacity: settled ? 1 : 0.16 + 0.84 * lockIn,
            filter: !settled && blur > 0.05 ? `blur(${blur.toFixed(2)}px)` : undefined,
          }}
        >
          <RequestCard
            location={location}
            itemTitle={itemTitle}
            quantityLabel={quantityLabel}
            quantityValue={quantityValue}
            budgetLabel={budgetLabel}
            budgetValue={budgetValue}
            tag={tag}
            ink={requestInk}
            accent={requestAccent}
            highlight={requestHighlight}
            style={{ boxShadow: cardShadow }}
          />

          {/* 卡片锁定时的一道纵向扫描光 */}
          <div
            style={{
              position: 'absolute',
              inset: 2,
              borderRadius: CARD_R - 2,
              overflow: 'hidden',
              pointerEvents: 'none',
              opacity: scanOpacity * lockIn,
            }}
          >
            <div
              style={{
                position: 'absolute',
                left: 0,
                right: 0,
                top: `${(-14 + scan * 108).toFixed(2)}%`,
                height: 112,
                background:
                  'linear-gradient(180deg, rgba(255,255,255,0), rgba(247,196,59,0.34) 46%, rgba(255,255,255,0.72) 50%, rgba(247,196,59,0.28) 54%, rgba(255,255,255,0))',
                filter: 'blur(1px)',
              }}
            />
          </div>
          {beam}
        </div>
      </div>

      <div
        style={{
          position: 'absolute',
          left: 1538,
          top: 494,
          width: 340,
          color: '#a3cec6',
          fontSize: 32,
          lineHeight: 1.55,
          fontFamily: FONT_CN,
          opacity: noteIn,
          transform: `translateX(${((1 - noteIn) * 12).toFixed(2)}px)`,
        }}
      >
        <div>{sideLine1}</div>
        <div style={{ color: C.gold, fontWeight: 750, whiteSpace: 'nowrap' }}>{sideLine2}</div>
      </div>

      {/* 底部舞台擦光，压在字幕后方 */}
      <div
        style={{
          position: 'absolute',
          left: 0,
          right: 0,
          bottom: 0,
          height: 150,
          background: 'linear-gradient(180deg, rgba(4,21,22,0), rgba(4,21,22,0.38))',
          pointerEvents: 'none',
        }}
      />
    </StageBackdrop>
  );
};

RequestScene.displayName = 'RequestScene';
