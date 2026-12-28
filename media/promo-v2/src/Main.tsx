import React from 'react';
import {
  AbsoluteFill,
  Audio,
  Sequence,
  interpolate,
  staticFile,
} from 'remotion';
import { ApprovalConverge } from './shots/ApprovalConverge';
import { FunctionsMap } from './shots/FunctionsMap';
import { OpeningHero } from './shots/OpeningHero';
import { OutroLaunch } from './shots/OutroLaunch';
import { RequestEmbed } from './shots/RequestEmbed';
import { WorkflowCanvas } from './shots/WorkflowCanvas';
import { SFX_CUES } from './sound';
import { COLORS, CLAMP } from './theme';
import {
  BGM_START_FROM_FRAME,
  BGM_TRACK,
  SHOTS,
  SHOT_DURATIONS,
  TOTAL_FRAMES,
} from './timeline';

export type SupplyChainPromoV2Props = {
  bgm?: boolean;
};

export const SupplyChainPromoV2: React.FC<SupplyChainPromoV2Props> = ({ bgm = true }) => {
  return (
    <AbsoluteFill style={{ background: COLORS.deep1, overflow: 'hidden' }}>
      <Sequence from={SHOTS.open.from} durationInFrames={SHOT_DURATIONS.open} name="S1 聚光开场">
        <OpeningHero />
      </Sequence>
      <Sequence
        from={SHOTS.request.from}
        durationInFrames={SHOT_DURATIONS.request}
        name="S2 采购申请 · 四行嵌入"
      >
        <RequestEmbed />
      </Sequence>
      <Sequence
        from={SHOTS.functions.from}
        durationInFrames={SHOT_DURATIONS.functions}
        name="S3 功能全景 · 24 入口"
      >
        <FunctionsMap />
      </Sequence>
      <Sequence
        from={SHOTS.workflow.from}
        durationInFrames={SHOT_DURATIONS.workflow}
        name="S4 流程定义"
      >
        <WorkflowCanvas />
      </Sequence>
      <Sequence
        from={SHOTS.approval.from}
        durationInFrames={SHOT_DURATIONS.approval}
        name="S5 并行审批"
      >
        <ApprovalConverge />
      </Sequence>
      <Sequence
        from={SHOTS.outro.from}
        durationInFrames={SHOT_DURATIONS.outro}
        name="S6 发布会合影"
      >
        <OutroLaunch />
      </Sequence>

      {bgm ? (
        <Sequence from={0} durationInFrames={TOTAL_FRAMES} name="BGM · Cat Walk">
          <Audio
            src={staticFile(BGM_TRACK.file)}
            startFrom={BGM_START_FROM_FRAME}
            volume={(frame) => {
              const fadeIn = interpolate(frame, [0, 12], [0, 1], CLAMP);
              const fadeOut = interpolate(
                frame,
                [TOTAL_FRAMES - 24, TOTAL_FRAMES - 2],
                [1, 0],
                CLAMP,
              );
              return BGM_TRACK.volume * fadeIn * fadeOut;
            }}
          />
        </Sequence>
      ) : null}

      {SFX_CUES.map((cue) => (
        <Sequence
          key={cue.id}
          from={cue.from}
          durationInFrames={cue.durationInFrames}
          name={`SFX · ${cue.id}`}
        >
          <Audio src={staticFile(cue.src)} volume={cue.volume} />
        </Sequence>
      ))}
    </AbsoluteFill>
  );
};
