import React from 'react';
import { AbsoluteFill, Audio, Sequence, staticFile } from 'remotion';
import { C } from './theme';
import {
  BGM,
  CAPTIONS,
  SFX,
  SHOTS,
  TOTAL,
  VOICE,
} from './timeline';
import { CaptionStrip, CAPTION_DEFAULTS } from './components/CaptionStrip';
import { RequestScene, REQUEST_SCENE_DEFAULTS } from './scenes/RequestScene';
import { QuestionScene, QUESTION_SCENE_DEFAULTS } from './scenes/QuestionScene';
import { DashboardScene, DASHBOARD_SCENE_DEFAULTS } from './scenes/DashboardScene';
import { FunctionsScene, FUNCTIONS_SCENE_DEFAULTS } from './scenes/FunctionsScene';
import { WorkflowScene, WORKFLOW_SCENE_DEFAULTS } from './scenes/WorkflowScene';
import { ApprovalScene, APPROVAL_SCENE_DEFAULTS } from './scenes/ApprovalScene';
import { BrandScene, BRAND_SCENE_DEFAULTS } from './scenes/BrandScene';

export type PromoMainProps = {
  bgm?: boolean;
};

export const PromoMain: React.FC<PromoMainProps> = ({ bgm = true }) => {
  return (
    <AbsoluteFill style={{ background: C.deep, overflow: 'hidden' }}>
      <Sequence from={SHOTS.request.from} durationInFrames={SHOTS.request.duration} name="S1 request">
        <RequestScene {...REQUEST_SCENE_DEFAULTS} />
      </Sequence>
      <Sequence from={SHOTS.question.from} durationInFrames={SHOTS.question.duration} name="S2 question">
        <QuestionScene {...QUESTION_SCENE_DEFAULTS} />
      </Sequence>
      <Sequence from={SHOTS.dashboard.from} durationInFrames={SHOTS.dashboard.duration} name="S3 dashboard">
        <DashboardScene {...DASHBOARD_SCENE_DEFAULTS} />
      </Sequence>
      <Sequence from={SHOTS.functions.from} durationInFrames={SHOTS.functions.duration} name="S4 functions">
        <FunctionsScene {...FUNCTIONS_SCENE_DEFAULTS} />
      </Sequence>
      <Sequence from={SHOTS.workflow.from} durationInFrames={SHOTS.workflow.duration} name="S5 workflow">
        <WorkflowScene {...WORKFLOW_SCENE_DEFAULTS} />
      </Sequence>
      <Sequence from={SHOTS.approval.from} durationInFrames={SHOTS.approval.duration} name="S6 approval">
        <ApprovalScene {...APPROVAL_SCENE_DEFAULTS} />
      </Sequence>
      <Sequence from={SHOTS.brand.from} durationInFrames={SHOTS.brand.duration} name="S7 brand">
        <BrandScene {...BRAND_SCENE_DEFAULTS} />
      </Sequence>

      {/* 固定九句中文旁白：全片只使用公开可复现的本地文件 */}
      <Sequence from={0} durationInFrames={TOTAL} name="Voiceover">
        <Audio src={staticFile(VOICE.src)} volume={VOICE.volume} />
      </Sequence>

      {/* SFX 起点已按「目标峰值帧 − 音源峰值滞后 − 输出音轨偏移」计算 */}
      {SFX.map((s) => (
        <Sequence
          key={s.id}
          from={s.from}
          durationInFrames={s.duration}
          name={`SFX ${s.label}`}
        >
          <Audio src={staticFile(s.src)} volume={s.volume} />
        </Sequence>
      ))}

      {bgm ? (
        <Sequence from={0} durationInFrames={BGM.duration} name="Original BGM">
          <Audio src={staticFile(BGM.src)} volume={BGM.volume} />
        </Sequence>
      ) : null}

      {/* 常驻字幕：九句与旁白逐句同步，亮/暗底自动换皮 */}
      {CAPTIONS.map((c) => (
        <Sequence
          key={c.id}
          from={c.from}
          durationInFrames={c.duration}
          name={`Caption ${c.id}`}
        >
          <CaptionStrip
            text={c.text}
            bottom={CAPTION_DEFAULTS.bottom}
            fontSize={CAPTION_DEFAULTS.fontSize}
            tone={c.tone}
            duration={c.duration}
          />
        </Sequence>
      ))}
    </AbsoluteFill>
  );
};

PromoMain.displayName = 'PromoMain';
