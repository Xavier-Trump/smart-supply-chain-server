export const FPS = 30;
export const WIDTH = 1920;
export const HEIGHT = 1080;

// Cat Walk (Arulo, Mixkit Stock Music Free License), fitted by scripts/analyze_bgm.py.
export const SOURCE_BEAT0_SEC = 0.7084993589965698;
export const BEAT_SEC = 0.4615577666524465;
export const EXCERPT_SOURCE_BEAT = 37;
export const EXCERPT_BEATS = 91;

// Picture cuts use the raw beat grid while BGM starts at 535f to compensate AAC priming.
export const PICTURE_BEAT_ORIGIN_FRAME = 534;
export const PICTURE_BEAT_ORIGIN_SEC = PICTURE_BEAT_ORIGIN_FRAME / FPS;
export const BGM_START_FROM_FRAME = 535;
export const EXCERPT_RELATIVE_BEAT0_SEC =
  SOURCE_BEAT0_SEC + EXCERPT_SOURCE_BEAT * BEAT_SEC - PICTURE_BEAT_ORIGIN_SEC;

// Measured post-render pipeline offset (Remotion 4.0.484 + H.264/AAC 48 kHz MP4).
export const OUTPUT_AUDIO_OFFSET_F = 1.2755;

export const beatT = (beat: number) =>
  EXCERPT_RELATIVE_BEAT0_SEC + beat * BEAT_SEC;
export const beatF = (beat: number) => Math.round(beatT(beat) * FPS);

export const TOTAL_FRAMES = beatF(EXCERPT_BEATS);

export const SHOTS = {
  open: { from: beatF(0), to: beatF(14), label: 'S1 聚光开场 · 让每一笔采购都有迹可循' },
  request: { from: beatF(14), to: beatF(26), label: 'S2 采购申请 · 四行嵌入' },
  functions: { from: beatF(26), to: beatF(41), label: 'S3 功能全景 · 4 大模块 24 入口' },
  workflow: { from: beatF(41), to: beatF(57), label: 'S4 流程定义 · 真实画布检视' },
  approval: { from: beatF(57), to: beatF(73), label: 'S5 并行审批 · 全部通过才汇合' },
  outro: { from: beatF(73), to: beatF(91), label: 'S6 发布会合影 · 智慧供应链' },
} as const;

export type ShotId = keyof typeof SHOTS;

export const SHOT_DURATIONS = Object.fromEntries(
  Object.entries(SHOTS).map(([key, shot]) => [key, shot.to - shot.from]),
) as Record<ShotId, number>;

export const BGM_TRACK = {
  file: 'audio/bgm.mp3',
  title: 'Cat Walk',
  artist: 'Arulo',
  license: 'Mixkit Stock Music Free License',
  source: 'https://assets.mixkit.co/music/371/371.mp3',
  volume: 0.42,
};
