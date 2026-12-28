import {
  OUTPUT_AUDIO_OFFSET_F,
  SHOTS,
  beatF,
} from './timeline';

export type SfxCue = {
  id: string;
  from: number;
  durationInFrames: number;
  src: string;
  volume: number;
  targetPeakFrame?: number;
  note: string;
};

// 10ms energy peak measured by video-shotcraft sfx-source.py (manifest values × 30fps).
export const PEAK_F: Record<string, number> = {
  'fs-278204.mp3': 1.05,
  'fs-475896.mp3': 4.35,
  'fs-872341.mp3': 0.15,
  'fs-879272.mp3': 0.45,
  'fs-859482.mp3': 68.55,
  'fs-882994.mp3': 4.35,
  'fs-714565.mp3': 22.05,
  'fs-179780.mp3': 13.65,
  'fs-447909.mp3': 0,
};

export const sfxFrom = (targetPeakFrame: number, file: string) =>
  Math.max(
    0,
    Math.round(targetPeakFrame - (PEAK_F[file] ?? 0) - OUTPUT_AUDIO_OFFSET_F),
  );

const cue = (
  id: string,
  targetPeakFrame: number,
  file: string,
  volume: number,
  durationInFrames: number,
  note: string,
  directFrom?: number,
): SfxCue => ({
  id,
  from: directFrom ?? sfxFrom(targetPeakFrame, file),
  durationInFrames,
  src: `audio/sfx/${file}`,
  volume,
  targetPeakFrame,
  note,
});

const wipe = (
  id: string,
  cutFrame: number,
  volume: number,
  note: string,
): SfxCue =>
  cue(id, cutFrame, 'fs-179780.mp3', volume, 42, note);

export const SFX_CUES: SfxCue[] = [
  cue(
    'open-switch',
    SHOTS.open.from + 2,
    'fs-278204.mp3',
    0.62,
    22,
    'S1 f2 光池推闸',
  ),
  cue(
    'open-hero-rise',
    SHOTS.open.from + 56,
    'fs-475896.mp3',
    0.42,
    18,
    'S1 f56 工作台抬起',
  ),
  cue(
    'open-hero-land',
    SHOTS.open.from + 146,
    'fs-879272.mp3',
    0.5,
    22,
    'S1 f146 工作台归位',
  ),
  wipe('cut-open-request', SHOTS.request.from, 0.34, 'S1→S2 切镜'),
  cue(
    'request-typing',
    SHOTS.request.from + 4,
    'fs-447909.mp3',
    0.7,
    76,
    'S2 f4–f80 申请字段录入底噪',
    SHOTS.request.from + 4,
  ),
  wipe('cut-request-functions', SHOTS.functions.from, 0.32, 'S2→S3 切镜'),
  cue(
    'functions-select',
    SHOTS.functions.from + 166,
    'fs-278204.mp3',
    0.5,
    18,
    'S3 f166 选中流程定义',
  ),
  wipe('cut-functions-workflow', SHOTS.workflow.from, 0.34, 'S3→S4 切镜'),
  cue(
    'workflow-board-in',
    SHOTS.workflow.from + 14,
    'fs-475896.mp3',
    0.34,
    18,
    'S4 f14 流程画板入镜',
  ),
  cue(
    'workflow-check',
    SHOTS.workflow.from + 154,
    'fs-872341.mp3',
    0.76,
    20,
    'S4 f154 流程校验通过',
  ),
  wipe('cut-workflow-approval', SHOTS.approval.from, 0.34, 'S4→S5 切镜'),
  cue(
    'approval-finance-pass',
    SHOTS.approval.from + 62,
    'fs-278204.mp3',
    0.48,
    18,
    'S5 f62 财务核算通过',
  ),
  cue(
    'approval-purchase-pass',
    SHOTS.approval.from + 102,
    'fs-278204.mp3',
    0.46,
    18,
    'S5 f102 采购复核通过',
  ),
  cue(
    'approval-merge',
    SHOTS.approval.from + 154,
    'fs-879272.mp3',
    0.5,
    22,
    'S5 f154 审批完成并汇合放行',
  ),
  wipe('cut-approval-outro', SHOTS.outro.from, 0.36, 'S5→S6 切镜'),
  cue(
    'outro-riser',
    SHOTS.outro.from + 86,
    'fs-859482.mp3',
    0.42,
    92,
    'S6 合影收束与字标压印前的渐强',
  ),
  cue(
    'outro-impact',
    SHOTS.outro.from + 86,
    'fs-882994.mp3',
    0.62,
    60,
    'S6 f86 品牌字标落定',
  ),
  cue(
    'outro-shimmer',
    SHOTS.outro.from + 103,
    'fs-714565.mp3',
    1.12,
    78,
    'S6 f103 品牌分隔线与标语余韵',
  ),
];

export const SFX_GRID = {
  totalFrames: beatF(91),
  offsetFrames: OUTPUT_AUDIO_OFFSET_F,
};
