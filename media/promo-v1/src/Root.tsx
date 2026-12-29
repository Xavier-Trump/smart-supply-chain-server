import React from 'react';
import { Composition } from 'remotion';
import { SupplyChainPromoV2, type SupplyChainPromoV2Props } from './Main';
import { FPS, HEIGHT, TOTAL_FRAMES, WIDTH } from './timeline';

const defaultProps: SupplyChainPromoV2Props = { bgm: true };

export const Root: React.FC = () => (
  <Composition
    id="SupplyChainPromoV2"
    component={SupplyChainPromoV2}
    defaultProps={defaultProps}
    durationInFrames={TOTAL_FRAMES}
    fps={FPS}
    width={WIDTH}
    height={HEIGHT}
  />
);
