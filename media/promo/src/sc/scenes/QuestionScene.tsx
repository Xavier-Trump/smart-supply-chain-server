import React from 'react';
import { AbsoluteFill, Img, interpolate, staticFile, useCurrentFrame } from 'remotion';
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
  easeSoft,
  ramp,
  range,
} from '../theme';
import { RequestCard, REQUEST_DEFAULTS } from '../components/RequestCard';

export const QUESTION_SCENE_DEFAULTS = {
  brandName: '智慧供应链',
  requestNo: 'REQ · 016',
  location: REQUEST_DEFAULTS.location,
  itemTitle: REQUEST_DEFAULTS.itemTitle,
  quantityValue: REQUEST_DEFAULTS.quantityValue,
  budgetValue: REQUEST_DEFAULTS.budgetValue,
  compactSummary: '华东仓 · 16 台扫码器',
  questionKicker: '审批进度追踪 · TRACE THE REQUEST',
  questionLead: '这笔申请，',
  questionAccent: '哪一步',
  questionTail: '了？',
  accent: C.teal,
  highlight: C.goldDeep,
};

export type QuestionSceneProps = typeof QUESTION_SCENE_DEFAULTS;

const CARD_X = 410;
const CARD_Y = 292;
const SHRINK_START = 6;
const SHRINK_END = 27;
const QUESTION_IN = 29;
const WINDOW_IN = 64;
const WINDOW_ZOOM = 105;
const DURATION = 117;

export const QuestionScene: React.FC<Partial<QuestionSceneProps>> = ({
  brandName = QUESTION_SCENE_DEFAULTS.brandName,
  requestNo = QUESTION_SCENE_DEFAULTS.requestNo,
  location = QUESTION_SCENE_DEFAULTS.location,
  itemTitle = QUESTION_SCENE_DEFAULTS.itemTitle,
  quantityValue = QUESTION_SCENE_DEFAULTS.quantityValue,
  budgetValue = QUESTION_SCENE_DEFAULTS.budgetValue,
  compactSummary = QUESTION_SCENE_DEFAULTS.compactSummary,
  questionKicker = QUESTION_SCENE_DEFAULTS.questionKicker,
  questionLead = QUESTION_SCENE_DEFAULTS.questionLead,
  questionAccent = QUESTION_SCENE_DEFAULTS.questionAccent,
  questionTail = QUESTION_SCENE_DEFAULTS.questionTail,
  accent = QUESTION_SCENE_DEFAULTS.accent,
  highlight = QUESTION_SCENE_DEFAULTS.highlight,
}) => {
  const frame = useCurrentFrame();

  const shrink = range(frame, SHRINK_START, SHRINK_END, easeInOut);
  const cardOriginalOpacity = 1 - ramp(frame, 21, 8, easeOut);
  const compactOpacity = ramp(frame, 22, 10, easeOut);
  const compactScale = interpolate(frame, [22, 34], [0.88, 1], {
    ...CLAMP,
    easing: easeSoft,
  });

  const lines = ramp(frame, 14, 28, easeOut);
  const questionIn = ramp(frame, QUESTION_IN, 17, easeOut);
  const questionBlur = (1 - questionIn) * 6;

  const windowIn = ramp(frame, WINDOW_IN, 42, easeSoft);
  const zoomTail = range(frame, WINDOW_ZOOM, DURATION, easeInOut);
  const windowScale = 0.76 + 0.24 * windowIn + 0.1 * zoomTail;
  const windowY = 300 * (1 - windowIn) + 8 * zoomTail;
  const windowRotX = 12 * (1 - windowIn);
  const windowOpacity = ramp(frame, WINDOW_IN, 16, easeOut);

  const headerOpacity = 1 - ramp(frame, 5, 15, easeOut);
  const noteOpacity = 1 - ramp(frame, 5, 14, easeOut);
  const railFade = ramp(frame, 30, 26, easeOut);

  return (
    <StageBackdrop warm brightAt={{ x: 54, y: 46 }}>
      {/* 与 S1 尾部保持相近的舞台光池，切镜时主体不跳 */}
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
          opacity: 0.72 * (1 - 0.45 * shrink),
          pointerEvents: 'none',
        }}
      />

      {/* 数据空间：从收束卡片向右拉出的流线与纵深标尺 */}
      <svg
        width={1920}
        height={1080}
        viewBox="0 0 1920 1080"
        style={{ position: 'absolute', inset: 0, pointerEvents: 'none' }}
      >
        <defs>
          <linearGradient id="qs-rail" x1="0" x2="1" y1="0" y2="0">
            <stop offset="0" stopColor={accent} stopOpacity="0.05" />
            <stop offset="0.28" stopColor={accent} stopOpacity="0.68" />
            <stop offset="1" stopColor={C.gold} stopOpacity="0.14" />
          </linearGradient>
        </defs>
        {[
          { y: 202, end: 1840, start: 17 },
          { y: 232, end: 1888, start: 10 },
          { y: 266, end: 1810, start: 21 },
          { y: 330, end: 1730, start: 25 },
          { y: 458, end: 1880, start: 18 },
          { y: 620, end: 1780, start: 28 },
        ].map((line, i) => {
          const p = range(frame, line.start, line.start + 30, easeOut);
          return (
            <g key={i} opacity={0.26 + (i === 1 ? 0.3 : 0)}>
              <line
                x1={770}
                x2={line.end}
                y1={line.y}
                y2={line.y}
                stroke="url(#qs-rail)"
                strokeWidth={i === 1 ? 2 : 1.2}
                pathLength={1}
                strokeDasharray={1}
                strokeDashoffset={1 - p}
              />
              <circle
                cx={line.end}
                cy={line.y}
                r={i === 1 ? 4.5 : 3}
                fill={i === 1 ? C.gold : accent}
                opacity={p}
              />
            </g>
          );
        })}
        {[880, 1040, 1220, 1420, 1640].map((x, i) => {
          const p = ramp(frame, 18 + i * 3, 22, easeOut);
          return (
            <line
              key={x}
              x1={x}
              x2={x}
              y1={232 - 64 * p}
              y2={232 + 64 * p}
              stroke={alpha(C.white, 0.14 * p)}
              strokeWidth={1.2}
            />
          );
        })}
        <circle
          cx={430}
          cy={232}
          r={140 + 80 * lines}
          fill="none"
          stroke={alpha(accent, 0.22 * (1 - lines))}
          strokeWidth={2}
        />
        <circle
          cx={430}
          cy={232}
          r={190 + 90 * lines}
          fill="none"
          stroke={alpha(C.gold, 0.18 * (1 - lines))}
          strokeWidth={1.5}
        />
      </svg>

      {/* 顶部品牌区：前 20 帧与 S1 连续，随后让位给问题 */}
      <div
        style={{
          position: 'absolute',
          left: 104,
          top: 70,
          display: 'flex',
          alignItems: 'center',
          gap: 22,
          opacity: headerOpacity,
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
          top: 80,
          textAlign: 'right',
          color: C.gold,
          fontSize: 34,
          lineHeight: 1.1,
          fontWeight: 800,
          letterSpacing: '0.08em',
          opacity: headerOpacity,
          fontFamily: FONT_NUM,
        }}
      >
        {requestNo}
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
          opacity: noteOpacity,
          fontFamily: FONT_CN,
        }}
      >
        <div>一笔申请</div>
        <div style={{ color: C.gold, fontWeight: 750, whiteSpace: 'nowrap' }}>
          如何走到审批终点？
        </div>
      </div>

      {/* 原采购申请卡：收起成左上流程节点 */}
      {cardOriginalOpacity > 0.001 ? (
        <div
          style={{
            position: 'absolute',
            left: CARD_X,
            top: CARD_Y,
            width: 1120,
            height: 520,
            transformOrigin: '50% 50%',
            transform: `translate(${(-540 * shrink).toFixed(2)}px, ${(-322 * shrink).toFixed(2)}px) scale(${(1 - 0.58 * shrink).toFixed(4)})`,
            opacity: cardOriginalOpacity,
            filter: shrink > 0.55 ? `blur(${((shrink - 0.55) * 7).toFixed(2)}px)` : undefined,
          }}
        >
          <RequestCard
            location={location}
            itemTitle={itemTitle}
            quantityValue={quantityValue}
            budgetValue={budgetValue}
          />
        </div>
      ) : null}

      {/* 收束后的流程编号节点 */}
      <div
        style={{
          position: 'absolute',
          left: 100,
          top: 120,
          width: 660,
          height: 196,
          boxSizing: 'border-box',
          borderRadius: 28,
          padding: '24px 28px',
          background: 'linear-gradient(155deg, rgba(249,255,253,0.98), rgba(229,245,240,0.96))',
          border: '2px solid rgba(255,255,255,0.86)',
          boxShadow:
            '0 24px 70px rgba(0,10,12,0.38), 0 0 0 1px rgba(64,156,139,0.18), inset 0 2px 0 #fff',
          opacity: compactOpacity,
          transform: `scale(${compactScale.toFixed(4)})`,
          transformOrigin: '20% 50%',
          fontFamily: FONT_CN,
          overflow: 'hidden',
        }}
      >
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            gap: 12,
            color: accent,
            fontSize: 32,
            lineHeight: 1.1,
            fontWeight: 800,
            letterSpacing: '0.05em',
          }}
        >
          <span
            style={{
              padding: '3px 12px',
              borderRadius: 999,
              background: '#dff2ed',
              fontFamily: FONT_NUM,
              fontSize: 32,
              letterSpacing: '0.04em',
            }}
          >
            {requestNo}
          </span>
          采购申请 · 流程节点
        </div>
        <div
          style={{
            marginTop: 15,
            display: 'flex',
            alignItems: 'baseline',
            justifyContent: 'space-between',
            gap: 18,
          }}
        >
          <div
            style={{
              color: C.ink,
              fontSize: 36,
              lineHeight: 1.15,
              fontWeight: 850,
              whiteSpace: 'nowrap',
            }}
          >
            {compactSummary}
          </div>
          <div
            style={{
              fontFamily: FONT_NUM,
              color: highlight,
              fontSize: 34,
              lineHeight: 1,
              fontWeight: 760,
              whiteSpace: 'nowrap',
            }}
          >
            {budgetValue}
          </div>
        </div>
        <div
          style={{
            marginTop: 18,
            height: 6,
            borderRadius: 999,
            background: '#d8e9e4',
            overflow: 'hidden',
          }}
        >
          <div
            style={{
              width: `${(18 + 20 * compactOpacity).toFixed(1)}%`,
              height: '100%',
              borderRadius: 999,
              background: `linear-gradient(90deg, ${accent}, ${C.gold})`,
            }}
          />
        </div>
      </div>

      {/* 问题落定 */}
      <div
        style={{
          position: 'absolute',
          left: 100,
          top: 344,
          width: 780,
          opacity: questionIn,
          transform: `translateY(${((1 - questionIn) * 24).toFixed(2)}px)`,
          filter: questionBlur > 0.05 ? `blur(${questionBlur.toFixed(2)}px)` : undefined,
          fontFamily: FONT_CN,
        }}
      >
        <div
          style={{
            color: '#78cfc0',
            fontSize: 32,
            lineHeight: 1.25,
            fontWeight: 750,
            letterSpacing: '0.1em',
            whiteSpace: 'nowrap',
          }}
        >
          {questionKicker}
        </div>
        <div
          style={{
            marginTop: 16,
            color: '#f7fbfa',
            fontSize: 62,
            lineHeight: 1.24,
            fontWeight: 850,
            letterSpacing: '-0.03em',
            whiteSpace: 'nowrap',
            textShadow: '0 8px 28px rgba(0,10,11,0.38)',
          }}
        >
          <div>{questionLead}</div>
          <div>
            现在走到
            <span style={{ color: C.gold }}>{questionAccent}</span>
            {questionTail}
          </div>
        </div>
      </div>

      {/* 真实工作台窗口从纵深托起，并在尾段朝 S3 推近 */}
      <div
        style={{
          position: 'absolute',
          inset: 0,
          perspective: 1600,
          perspectiveOrigin: '1200px 760px',
          pointerEvents: 'none',
        }}
      >
        <div
          style={{
            position: 'absolute',
            left: 480,
            top: 574,
            width: 1380,
            height: 776,
            borderRadius: 28,
            overflow: 'hidden',
            background: '#fff',
            border: '1px solid rgba(230,247,242,0.72)',
            boxShadow:
              '0 48px 120px rgba(0,8,10,0.58), 0 0 0 1px rgba(62,172,152,0.2), 0 0 70px rgba(47,194,168,0.16)',
            opacity: windowOpacity,
            transformOrigin: '50% 0%',
            transform: `translateY(${windowY.toFixed(2)}px) rotateX(${windowRotX.toFixed(3)}deg) scale(${windowScale.toFixed(4)})`,
          }}
        >
          <Img
            src={staticFile('textures/live/dashboard-flow.png')}
            style={{ width: '100%', height: '100%', display: 'block', objectFit: 'cover' }}
          />
          <div
            style={{
              position: 'absolute',
              inset: 0,
              background:
                'linear-gradient(180deg, rgba(255,255,255,0.08), rgba(5,34,33,0) 24%, rgba(5,34,33,0.08))',
              pointerEvents: 'none',
            }}
          />
          <div
            style={{
              position: 'absolute',
              top: 18,
              right: 18,
              padding: '8px 15px',
              borderRadius: 999,
              background: 'rgba(7,35,35,0.82)',
              border: '1px solid rgba(255,255,255,0.2)',
              color: '#d8eee9',
              fontSize: 32,
              lineHeight: 1.15,
              letterSpacing: '0.08em',
              opacity: railFade,
              fontFamily: FONT_CN,
            }}
          >
            真实工作台 · WORKBENCH
          </div>
        </div>
      </div>

      <div
        style={{
          position: 'absolute',
          left: 0,
          right: 0,
          bottom: 0,
          height: 150,
          background: 'linear-gradient(180deg, rgba(4,21,22,0), rgba(4,21,22,0.5))',
          pointerEvents: 'none',
        }}
      />
      <AbsoluteFill style={{ pointerEvents: 'none', boxShadow: 'inset 0 0 130px rgba(0,12,12,0.46)' }} />
    </StageBackdrop>
  );
};

QuestionScene.displayName = 'QuestionScene';
