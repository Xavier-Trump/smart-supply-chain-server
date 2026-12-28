import React from 'react';
import { useCurrentFrame } from 'remotion';
import {
  C,
  DogLogo,
  FONT_CN,
  FONT_NUM,
  StageBackdrop,
  alpha,
  easeInOut,
  easeOut,
  easeSoftBack,
  ramp,
  range,
} from '../theme';

export const WORKFLOW_SCENE_DEFAULTS = {
  eyebrow: '流程设计 · WORKFLOW BUILDER',
  titleLead: '把审批步骤，',
  titleAccent: '连成一张流程图',
  brandName: '智慧供应链管理系统',
  flowName: '采购申请审批 · 华东仓扫码设备',
  publishedLabel: '已保存',
  autoLayoutLabel: '校验',
  zoomLabel: '100%',
  exportLabel: '保存流程',
  submitLabel: '提交申请',
  departmentLabel: '部门审批',
  financeLabel: '财务核算',
  purchaseLabel: '采购复核',
  finishLabel: '审批完成',
};

export type WorkflowSceneProps = typeof WORKFLOW_SCENE_DEFAULTS;

const CANVAS_LEFT = 92;
const CANVAS_TOP = 214;
const CANVAS_W = 1736;
const CANVAS_H = 730;

type WireProps = {
  d: string;
  progress: number;
  color: string;
};

const Wire: React.FC<WireProps> = ({ d, progress, color }) => (
  <path
    d={d}
    fill="none"
    stroke={color}
    strokeWidth={5.5}
    strokeLinecap="round"
    strokeLinejoin="round"
    pathLength={1}
    strokeDasharray={1}
    strokeDashoffset={1 - progress}
    opacity={progress > 0.001 ? 1 : 0}
  />
);

const BoxNode: React.FC<{
  x: number;
  y: number;
  w: number;
  h: number;
  label: string;
  appear: number;
  frame: number;
  bg: string;
  border: string;
  color: string;
  origin?: string;
}> = ({ x, y, w, h, label, appear, frame, bg, border, color, origin = '0% 50%' }) => {
  const pop = ramp(frame, appear, 10, easeSoftBack);
  const opacity = ramp(frame, appear, 5, easeOut);
  return (
    <div
      style={{
        position: 'absolute',
        left: x,
        top: y,
        width: w,
        height: h,
        boxSizing: 'border-box',
        borderRadius: 23,
        background: bg,
        border: `3px solid ${border}`,
        color,
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        boxShadow: `0 14px 32px rgba(20,67,61,0.11), 0 0 0 1px ${alpha(border, 0.08)}`,
        opacity,
        transform: `scale(${(0.66 + 0.34 * pop).toFixed(4)})`,
        transformOrigin: origin,
        fontFamily: FONT_CN,
        fontSize: 36,
        lineHeight: 1,
        fontWeight: 780,
        letterSpacing: '-0.015em',
        whiteSpace: 'nowrap',
      }}
    >
      {label}
    </div>
  );
};

const CircleNode: React.FC<{
  cx: number;
  cy: number;
  label: string;
  appear: number;
  frame: number;
  border: string;
  fill: string;
  labelColor: string;
}> = ({ cx, cy, label, appear, frame, border, fill, labelColor }) => {
  const pop = ramp(frame, appear, 8, easeSoftBack);
  const opacity = ramp(frame, appear, 5, easeOut);
  const r = 31;
  return (
    <>
      <div
        style={{
          position: 'absolute',
          left: cx - r,
          top: cy - r,
          width: r * 2,
          height: r * 2,
          boxSizing: 'border-box',
          borderRadius: '50%',
          background: fill,
          border: `3px solid ${border}`,
          boxShadow: '0 12px 26px rgba(20,67,61,0.10)',
          opacity,
          transform: `scale(${(0.64 + 0.36 * pop).toFixed(4)})`,
          transformOrigin: '50% 50%',
        }}
      />
      <div
        style={{
          position: 'absolute',
          left: cx - 80,
          width: 160,
          top: cy + r + 15,
          textAlign: 'center',
          color: labelColor,
          fontFamily: FONT_CN,
          fontSize: 32,
          lineHeight: 1,
          fontWeight: 720,
          whiteSpace: 'nowrap',
          opacity: ramp(frame, appear + 2, 7, easeOut),
          transform: `translateY(${((1 - ramp(frame, appear + 2, 7, easeOut)) * 8).toFixed(2)}px)`,
        }}
      >
        {label}
      </div>
    </>
  );
};

const Gateway: React.FC<{
  cx: number;
  cy: number;
  appear: number;
  frame: number;
  color: string;
}> = ({ cx, cy, appear, frame, color }) => {
  const pop = ramp(frame, appear, 10, easeSoftBack);
  const opacity = ramp(frame, appear, 5, easeOut);
  return (
    <div
      style={{
        position: 'absolute',
        left: cx - 31,
        top: cy - 31,
        width: 62,
        height: 62,
        boxSizing: 'border-box',
        borderRadius: 10,
        background: '#ffffff',
        border: `3px solid ${color}`,
        boxShadow: '0 9px 24px rgba(20,67,61,0.12)',
        display: 'grid',
        placeItems: 'center',
        opacity,
        transform: `rotate(45deg) scale(${(0.62 + 0.38 * pop).toFixed(4)})`,
        transformOrigin: '50% 50%',
      }}
    >
      <span
        style={{
          transform: 'rotate(-45deg)',
          color,
          fontFamily: FONT_NUM,
          fontSize: 32,
          lineHeight: 1,
          fontWeight: 800,
        }}
      >
        +
      </span>
    </div>
  );
};

export const WorkflowScene: React.FC<Partial<WorkflowSceneProps>> = ({
  eyebrow = WORKFLOW_SCENE_DEFAULTS.eyebrow,
  titleLead = WORKFLOW_SCENE_DEFAULTS.titleLead,
  titleAccent = WORKFLOW_SCENE_DEFAULTS.titleAccent,
  brandName = WORKFLOW_SCENE_DEFAULTS.brandName,
  flowName = WORKFLOW_SCENE_DEFAULTS.flowName,
  publishedLabel = WORKFLOW_SCENE_DEFAULTS.publishedLabel,
  autoLayoutLabel = WORKFLOW_SCENE_DEFAULTS.autoLayoutLabel,
  zoomLabel = WORKFLOW_SCENE_DEFAULTS.zoomLabel,
  exportLabel = WORKFLOW_SCENE_DEFAULTS.exportLabel,
  submitLabel = WORKFLOW_SCENE_DEFAULTS.submitLabel,
  departmentLabel = WORKFLOW_SCENE_DEFAULTS.departmentLabel,
  financeLabel = WORKFLOW_SCENE_DEFAULTS.financeLabel,
  purchaseLabel = WORKFLOW_SCENE_DEFAULTS.purchaseLabel,
  finishLabel = WORKFLOW_SCENE_DEFAULTS.finishLabel,
}) => {
  const frame = useCurrentFrame();
  const canvasIn = ramp(frame, 0, 14, easeOut);
  const headerIn = ramp(frame, 2, 14, easeOut);
  const brandIn = ramp(frame, 8, 16, easeOut);

  const edges = {
    submitDept: ramp(frame, 12, 16, easeOut),
    deptGateway: ramp(frame, 34, 14, easeOut),
    financeBranch: ramp(frame, 54, 16, easeOut),
    purchaseBranch: ramp(frame, 58, 18, easeOut),
    financeMerge: ramp(frame, 84, 16, easeOut),
    purchaseMerge: ramp(frame, 86, 18, easeOut),
    mergeFinish: ramp(frame, 106, 12, easeOut),
  };

  // 所有节点与收束呼吸在 122f 前落定，留 33f（1.10s）给终态静止阅读。
  const breathe = ramp(frame, 108, 14, easeInOut);
  const treeScale = 1 + 0.008 * Math.sin(Math.PI * breathe);

  return (
    <StageBackdrop warm brightAt={{ x: 74, y: 42 }}>
      {/* 标题区 */}
      <div
        style={{
          position: 'absolute',
          left: 100,
          top: 54,
          fontFamily: FONT_CN,
          opacity: headerIn,
          transform: `translateY(${((1 - headerIn) * 14).toFixed(2)}px)`,
        }}
      >
        <div
          style={{
            color: '#78cfc0',
            fontSize: 32,
            lineHeight: 1.2,
            fontWeight: 760,
            letterSpacing: '0.13em',
            whiteSpace: 'nowrap',
          }}
        >
          {eyebrow}
        </div>
        <div
          style={{
            marginTop: 12,
            color: '#f7fbfa',
            fontSize: 60,
            lineHeight: 1.08,
            fontWeight: 850,
            letterSpacing: '-0.035em',
            whiteSpace: 'nowrap',
            textShadow: '0 6px 24px rgba(0,10,11,0.26)',
          }}
        >
          {titleLead}
          <span style={{ color: C.gold }}>{titleAccent}</span>
        </div>
      </div>

      <div
        style={{
          position: 'absolute',
          right: 102,
          top: 70,
          display: 'flex',
          alignItems: 'center',
          gap: 13,
          color: '#b9d9d3',
          fontSize: 32,
          lineHeight: 1.2,
          fontFamily: FONT_CN,
          opacity: brandIn,
          whiteSpace: 'nowrap',
        }}
      >
        <DogLogo size={46} />
        {brandName}
      </div>

      {/* 浅色流程画布 */}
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
          border: '1px solid rgba(255,255,255,0.68)',
          boxShadow: '0 36px 110px rgba(0,10,11,0.46)',
          opacity: canvasIn,
          transform: `translateY(${((1 - canvasIn) * 26).toFixed(2)}px) scale(${(0.985 + 0.015 * canvasIn).toFixed(4)})`,
          transformOrigin: '50% 44%',
          fontFamily: FONT_CN,
          color: C.ink,
        }}
      >
        {/* 画布点阵 */}
        <div
          style={{
            position: 'absolute',
            inset: '86px 0 0',
            backgroundImage: 'radial-gradient(rgba(66,119,109,0.18) 1.25px, transparent 1.35px)',
            backgroundSize: '34px 34px',
            opacity: 0.42,
            pointerEvents: 'none',
          }}
        />

        {/* 画布工具栏 */}
        <div
          style={{
            position: 'absolute',
            left: 36,
            right: 36,
            top: 0,
            height: 86,
            boxSizing: 'border-box',
            display: 'flex',
            alignItems: 'center',
            borderBottom: '1px solid #dce9e5',
            zIndex: 5,
          }}
        >
          <div style={{ display: 'flex', alignItems: 'center', gap: 16 }}>
            <div
              style={{
                fontSize: 32,
                lineHeight: 1.1,
                fontWeight: 820,
                color: '#193f3a',
                whiteSpace: 'nowrap',
              }}
            >
              流程设计
            </div>
            <div
              style={{
                padding: '7px 13px',
                borderRadius: 999,
                background: '#e2f4ef',
                color: '#13786b',
                fontSize: 32,
                lineHeight: 1.1,
                fontWeight: 750,
                whiteSpace: 'nowrap',
              }}
            >
              {flowName}
            </div>
            <div style={{ display: 'flex', alignItems: 'center', gap: 8, color: '#5e7773', fontSize: 32 }}>
              <span style={{ width: 9, height: 9, borderRadius: '50%', background: '#168372' }} />
              {publishedLabel}
            </div>
          </div>

          <div style={{ marginLeft: 'auto', display: 'flex', gap: 12 }}>
            {[autoLayoutLabel, zoomLabel, exportLabel].map((label, i) => (
              <div
                key={label}
                style={{
                  height: 46,
                  padding: '0 14px',
                  boxSizing: 'border-box',
                  display: 'flex',
                  alignItems: 'center',
                  gap: 8,
                  borderRadius: 12,
                  border: '1px solid #d7e6e1',
                  background: i === 1 ? '#f7fbfa' : '#ffffff',
                  color: i === 1 ? '#1b443f' : '#536f6a',
                  fontSize: 32,
                  lineHeight: 1,
                  fontWeight: 650,
                  whiteSpace: 'nowrap',
                }}
              >
                {i === 0 ? (
                  <svg width={21} height={21} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.8}>
                    <path d="M4 7h7M4 17h7M17 4v7M17 13v7M4 7l3-3 3 3M17 17l3 3 3-3" strokeLinecap="round" strokeLinejoin="round" />
                  </svg>
                ) : null}
                {i === 2 ? (
                  <svg width={21} height={21} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.8}>
                    <path d="M12 3v12m0 0-4.5-4.5M12 15l4.5-4.5M4 20h16" strokeLinecap="round" strokeLinejoin="round" />
                  </svg>
                ) : null}
                {label}
              </div>
            ))}
          </div>
        </div>

        {/* 按真实 flow-diagram.png 的节点关系搭建：提交 → 部门 → 并行分支 → 汇合 → 完成 */}
        <div
          style={{
            position: 'absolute',
            left: 0,
            top: 86,
            width: CANVAS_W,
            height: CANVAS_H - 86,
            transform: `scale(${treeScale.toFixed(4)})`,
            transformOrigin: '50% 50%',
          }}
        >
          <svg
            width={CANVAS_W}
            height={CANVAS_H - 86}
            viewBox={`0 0 ${CANVAS_W} ${CANVAS_H - 86}`}
            style={{ position: 'absolute', inset: 0, overflow: 'visible' }}
          >
            <g transform="translate(0,-86)">
              <Wire
                d="M 207 414 H 358"
                progress={edges.submitDept}
                color="#168372"
              />
              <Wire
                d="M 582 414 H 705"
                progress={edges.deptGateway}
                color="#168372"
              />
              <Wire
                d="M 779 414 H 850 Q 872 414 872 392 V 318 Q 872 296 896 296 H 959"
                progress={edges.financeBranch}
                color="#168372"
              />
              <Wire
                d="M 779 414 H 850 Q 872 414 872 436 V 510 Q 872 532 896 532 H 959"
                progress={edges.purchaseBranch}
                color="#e47f32"
              />
              <Wire
                d="M 1209 296 H 1298 Q 1320 296 1320 318 V 392 Q 1320 414 1345 414"
                progress={edges.financeMerge}
                color="#168372"
              />
              <Wire
                d="M 1209 532 H 1298 Q 1320 532 1320 510 V 436 Q 1320 414 1345 414"
                progress={edges.purchaseMerge}
                color="#8fa7a2"
              />
              <Wire
                d="M 1435 414 H 1613"
                progress={edges.mergeFinish}
                color="#8fa7a2"
              />
            </g>
          </svg>

          {/* 坐标仍用画布全高（含工具栏 86px），由内部偏移还原 */}
          <div style={{ position: 'absolute', left: 0, top: -86, width: CANVAS_W, height: CANVAS_H }}>
            <CircleNode
              cx={176}
              cy={414}
              label={submitLabel}
              appear={8}
              frame={frame}
              border="#168372"
              fill="#e8f7f3"
              labelColor="#24443f"
            />

            <BoxNode
              x={358}
              y={369}
              w={224}
              h={90}
              label={departmentLabel}
              appear={26}
              frame={frame}
              bg="#e8f7f3"
              border="#178475"
              color="#105f55"
            />

            <Gateway cx={748} cy={414} appear={46} frame={frame} color="#168372" />

            <BoxNode
              x={959}
              y={251}
              w={250}
              h={90}
              label={financeLabel}
              appear={68}
              frame={frame}
              bg="#e8f7f3"
              border="#178475"
              color="#105f55"
            />

            <BoxNode
              x={959}
              y={487}
              w={250}
              h={90}
              label={purchaseLabel}
              appear={74}
              frame={frame}
              bg="#fff2e6"
              border="#e47f32"
              color="#8d430b"
            />

            <Gateway cx={1390} cy={414} appear={102} frame={frame} color="#8fa7a2" />

            <CircleNode
              cx={1644}
              cy={414}
              label={finishLabel}
              appear={108}
              frame={frame}
              border="#8fa7a2"
              fill="#f7faf9"
              labelColor="#24443f"
            />
          </div>
        </div>
      </div>
    </StageBackdrop>
  );
};

WorkflowScene.displayName = 'WorkflowScene';
