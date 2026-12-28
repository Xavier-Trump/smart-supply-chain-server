import React from 'react';
import { Composition } from 'remotion';
import { PromoMain } from './sc/Main';
import { FPS, HEIGHT, TOTAL, WIDTH } from './sc/timeline';

export const Root: React.FC = () => {
  return (
    <Composition
      id="SupplyChainPromo"
      component={PromoMain}
      defaultProps={{ bgm: true }}
      durationInFrames={TOTAL}
      fps={FPS}
      width={WIDTH}
      height={HEIGHT}
    />
  );
};
