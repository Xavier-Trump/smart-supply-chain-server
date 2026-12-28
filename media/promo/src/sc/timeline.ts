export const FPS = 30;
export const WIDTH = 1920;
export const HEIGHT = 1080;

export const SHOTS = {
  request: { from: 0, duration: 172, label: 'S1 采购申请 · 聚光主角卡' },
  question: { from: 172, duration: 117, label: 'S2 这笔申请走到哪一步' },
  dashboard: { from: 289, duration: 129, label: 'S3 工作台 · 真实页面点亮' },
  functions: { from: 418, duration: 311, label: 'S4 四大模块 · 24 个功能入口' },
  workflow: { from: 729, duration: 155, label: 'S5 流程定义 · 级联搭建' },
  approval: { from: 884, duration: 351, label: 'S6 并行审批 · 全部通过才放行' },
  brand: { from: 1235, duration: 145, label: 'S7 品牌字标 lockup' },
} as const;

export type ShotId = keyof typeof SHOTS;
export const TOTAL = SHOTS.brand.from + SHOTS.brand.duration;

type VoiceLine = {
  start: number;
  end: number;
  text: string;
  tone: 'dark' | 'light';
};

// 与 docs/voice-timing.json 同源；只读沿用用户已确认的九句旁白。
const VOICE_LINES: VoiceLine[] = [
  {
    start: 0.44,
    end: 5.408,
    text: '华东仓要采购十六台扫码器，预算一共是一万两千八百元。',
    tone: 'dark',
  },
  {
    start: 5.74,
    end: 9.236,
    text: '那么我们怎么知道这笔申请走到哪一步了？',
    tone: 'dark',
  },
  {
    start: 9.64,
    end: 13.478,
    text: '打开工作台，您可以查看最新待办和办理趋势。',
    tone: 'dark',
  },
  {
    start: 13.94,
    end: 16.769,
    text: '这里有四个模块，二十四个功能入口。',
    tone: 'light',
  },
  {
    start: 17.32,
    end: 23.813,
    text: '从权限管理、系统监控，到代码生成和流程管理，都能从左侧菜单进入。',
    tone: 'light',
  },
  {
    start: 24.29,
    end: 28.648,
    text: '打开流程定义，您可以把审批步骤连成一张流程图。',
    tone: 'dark',
  },
  {
    start: 29.48,
    end: 35.01,
    text: '部门审批通过后，财务会核对预算，采购同步复核设备需求。',
    tone: 'dark',
  },
  {
    start: 35.78,
    end: 40.646,
    text: '支持并行审批，同级部门全部通过后才会继续放行。',
    tone: 'dark',
  },
  {
    start: 41.15,
    end: 45.175,
    text: '智慧供应链管理系统，让审批进度一目了然。',
    tone: 'dark',
  },
];

export const CAPTIONS = VOICE_LINES.map((line, index) => {
  const from = Math.max(0, Math.round(line.start * FPS) - 2);
  const duration = Math.round((line.end - line.start) * FPS) + 8;
  return {
    id: `caption-${index + 1}`,
    from,
    duration,
    text: line.text,
    tone: line.tone,
  };
});

export type CaptionTone = 'dark' | 'light';

/**
 * 音源能量峰（audio-manifest.json，10ms 包络）换算到 30fps 的滞后帧数。
 * 这些是源文件的真值，不能为了对齐成片而修改。
 */
export const PEAK_LAG_F: Record<string, number> = {
  'audio/sfx/fs-179779.mp3': 0.435 * FPS,
  'audio/sfx/fs-877978.mp3': 0.295 * FPS,
  'audio/sfx/fs-786514.mp3': 0.185 * FPS,
  'audio/sfx/fs-879272.mp3': 0.015 * FPS,
  'audio/sfx/fs-877966.mp3': 2.205 * FPS,
  'audio/sfx/fs-778444.mp3': 0.545 * FPS,
  'audio/sfx/fs-262958.mp3': 0.005 * FPS,
  'audio/sfx/fs-549899.mp3': 0.005 * FPS,
};

export const SFX_DURATION_F: Record<string, number> = {
  'audio/sfx/fs-179779.mp3': 31,
  'audio/sfx/fs-877978.mp3': 40,
  'audio/sfx/fs-786514.mp3': 9,
  'audio/sfx/fs-879272.mp3': 16,
  'audio/sfx/fs-877966.mp3': 101,
  'audio/sfx/fs-778444.mp3': 19,
  'audio/sfx/fs-262958.mp3': 7,
  'audio/sfx/fs-549899.mp3': 27,
};

/**
 * 输出音轨固定偏移：Remotion 4.0.484 + H.264/AAC 48kHz mp4。
 * 2026-12-28 本片渲后实测：2048 samples @ 48kHz = 1.280f。
 * 交叉相关探针与残差见 out/qa-final/audio-offset-report.json。
 */
export const OUTPUT_AUDIO_OFFSET_F = 1.28;

/**
 * Sequence.from = 目标峰值帧 − 音源峰值滞后 − 输出音轨偏移。
 * 所有目标帧均写成 SHOTS.<id>.from + offset，镜头移动时自动跟随。
 */
export const sfxFrom = (targetPeakFrame: number, src: string) =>
  Math.max(0, Math.round(targetPeakFrame - (PEAK_LAG_F[src] ?? 0) - OUTPUT_AUDIO_OFFSET_F));

export type SfxCue = {
  id: string;
  label: string;
  targetPeakFrame: number;
  from: number;
  src: string;
  volume: number;
  duration: number;
};

const cue = (
  id: string,
  label: string,
  targetPeakFrame: number,
  src: string,
  volume: number,
): SfxCue => ({
  id,
  label,
  targetPeakFrame,
  from: sfxFrom(targetPeakFrame, src),
  src,
  volume,
  duration: SFX_DURATION_F[src],
});

const wipe = 'audio/sfx/fs-179779.mp3';
const fast = 'audio/sfx/fs-877978.mp3';
const short = 'audio/sfx/fs-786514.mp3';
const thud = 'audio/sfx/fs-879272.mp3';
const riser = 'audio/sfx/fs-877966.mp3';
const switchClick = 'audio/sfx/fs-778444.mp3';
const glassTap = 'audio/sfx/fs-262958.mp3';
const glassRing = 'audio/sfx/fs-549899.mp3';

export const SFX: SfxCue[] = [
  // S1 · 聚光灯开灯 → 卡片升起 → 轮廓扫过 → 卡片落位
  cue('request-open', '开灯 · wipe2', SHOTS.request.from + 14, wipe, 0.34),
  cue('request-lift', '卡片升起 · fast whoosh', SHOTS.request.from + 58, fast, 0.36),
  cue('request-scan', '轮廓光 · 玻璃杯余韵', SHOTS.request.from + 88, glassRing, 0.3),
  cue('request-land', '卡片落位 · low thud', SHOTS.request.from + 142, thud, 0.48),

  // S2 · 卡片收束 → 问句落定 → 工作台窗口托起
  cue('question-enter', '卡片收束 · fast whoosh', SHOTS.question.from + 14, fast, 0.31),
  cue('question-settle', '问句落定 · 玻璃敲击', SHOTS.question.from + 47, glassTap, 0.38),
  cue('question-window', '工作台托起 · short swoosh', SHOTS.question.from + 96, short, 0.48),

  // S3 · 入镜 + 四指标 / 趋势 / 待办共六格点亮 + 全亮
  cue('dashboard-enter', '工作台入镜 · short swoosh', SHOTS.dashboard.from + 7, short, 0.48),
  cue('dashboard-metric-1', '指标 01 · 玻璃敲击 1', SHOTS.dashboard.from + 28, glassTap, 0.38),
  cue('dashboard-metric-2', '指标 02 · 玻璃敲击 2', SHOTS.dashboard.from + 40, glassTap, 0.3),
  cue('dashboard-metric-3', '指标 03 · 玻璃敲击 3', SHOTS.dashboard.from + 52, glassTap, 0.34),
  cue('dashboard-metric-4', '指标 04 · 玻璃敲击 4', SHOTS.dashboard.from + 64, glassTap, 0.27),
  cue('dashboard-trend', '趋势区点亮 · metal switch', SHOTS.dashboard.from + 76, switchClick, 0.38),
  cue('dashboard-queue', '待办区点亮 · metal switch', SHOTS.dashboard.from + 88, switchClick, 0.36),
  cue('dashboard-lit', '六格全亮 · 玻璃杯余韵', SHOTS.dashboard.from + 110, glassRing, 0.3),

  // S4 · 24 项全览 + 四组强调 + 选中流程定义
  cue('functions-enter', '功能矩阵入镜 · wipe2', SHOTS.functions.from + 10, wipe, 0.32),
  cue('functions-group-1', '系统管理强调 · metal switch', SHOTS.functions.from + 104, switchClick, 0.34),
  cue('functions-group-2', '系统监控强调 · metal switch', SHOTS.functions.from + 143, switchClick, 0.34),
  cue('functions-group-3', '代码生成强调 · metal switch', SHOTS.functions.from + 176, switchClick, 0.36),
  cue('functions-group-4', '流程管理强调 · metal switch', SHOTS.functions.from + 199, switchClick, 0.36),
  cue('functions-select', '流程定义选中 · 玻璃敲击', SHOTS.functions.from + 272, glassTap, 0.38),

  // S5 · 连线带节点级联生成
  cue('workflow-enter', '流程画布入镜 · short swoosh', SHOTS.workflow.from + 5, short, 0.48),
  cue('workflow-submit', '提交申请节点 · metal click', SHOTS.workflow.from + 14, switchClick, 0.42),
  cue('workflow-dept', '部门审批节点 · metal click', SHOTS.workflow.from + 31, switchClick, 0.3),
  cue('workflow-split', '并行分支展开 · metal click', SHOTS.workflow.from + 60, switchClick, 0.33),
  cue('workflow-branches', '双分支落位 · 玻璃敲击', SHOTS.workflow.from + 79, glassTap, 0.36),
  cue('workflow-merge', '汇合网关落位 · metal click', SHOTS.workflow.from + 104, switchClick, 0.32),
  cue('workflow-done', '审批完成落位 · 玻璃杯余韵', SHOTS.workflow.from + 131, glassRing, 0.32),

  // S6 · 部门通过 → 双路并行 → 财务先通过但仍锁定 → 采购通过 → 汇合放行 → 完成
  cue('approval-enter', '审批画布入镜 · short swoosh', SHOTS.approval.from + 6, short, 0.48),
  cue('approval-dept', '部门审批通过 · 玻璃敲击', SHOTS.approval.from + 28, glassTap, 0.36),
  cue('approval-parallel', '双分支开始 · fast whoosh', SHOTS.approval.from + 38, fast, 0.33),
  cue('approval-finance', '财务先完成仍等待 · 玻璃敲击', SHOTS.approval.from + 140, glassTap, 0.34),
  cue('approval-riser', '等待全部通过的 riser · reverse swell', SHOTS.approval.from + 274, riser, 0.42),
  cue('approval-unlock', '汇合放行 · low thud', SHOTS.approval.from + 284, thud, 0.46),
  cue('approval-complete', '审批完成 · low thud', SHOTS.approval.from + 298, thud, 0.48),
  cue('approval-sparkle', '审批完成余韵 · 玻璃杯余韵', SHOTS.approval.from + 300, glassRing, 0.34),

  // S7 · 双弧收束 → 品牌图标落位 → 标语落定
  cue('brand-contract', '双弧收束 · wipe2', SHOTS.brand.from + 16, wipe, 0.35),
  cue('brand-land', '品牌图标落位 · low thud', SHOTS.brand.from + 36, thud, 0.5),
  cue('brand-sparkle', '品牌落位 · 玻璃杯余韵', SHOTS.brand.from + 38, glassRing, 0.36),
  cue('brand-tagline', '标语落定 · 轻玻璃余韵', SHOTS.brand.from + 60, glassRing, 0.28),
];

export const BGM = {
  src: 'audio/bgm.wav',
  volume: 1,
  duration: TOTAL,
} as const;

export const VOICE = {
  src: 'audio/voice-mix.wav',
  volume: 1,
} as const;
