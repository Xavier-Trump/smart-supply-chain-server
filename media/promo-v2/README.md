# 智慧供应链管理系统 · 静默配乐版 V2

本目录是面向产品主页与作品集的 42 秒无旁白宣传片工程。全片由 129.99 BPM House 配乐与 18 条克制 SFX 驱动，使用真实产品截图、独立时间线与 Remotion 工作台清单制作。

## 成片

| 文件 | 说明 |
|---|---|
| [out/promo.mp4](out/promo.mp4) · [Release 下载](https://github.com/Xavier-Trump/smart-supply-chain-server/releases/download/promo-v2-2026.12.29/promo.mp4) | 带 BGM 主版本，含 18 条音效，无旁白 |
| [out/promo-nobgm.mp4](out/promo-nobgm.mp4) · [Release 下载](https://github.com/Xavier-Trump/smart-supply-chain-server/releases/download/promo-v2-2026.12.29/promo-nobgm.mp4) | 无 BGM 版，仅保留 18 条音效，复用主版本视频流 |
| [out/qa-final/SupplyChainPromoV2.png](out/qa-final/SupplyChainPromoV2.png) · [Release 下载](https://github.com/Xavier-Trump/smart-supply-chain-server/releases/download/promo-v2-2026.12.29/SupplyChainPromoV2.png) | 封面静帧 |
| [out/qa-final](out/qa-final) · [证据包](https://github.com/Xavier-Trump/smart-supply-chain-server/releases/download/promo-v2-2026.12.29/promo-v2-qa-evidence.zip) | 抽帧、接触表、音频报告、拍点回测、哈希与工作台校验结果 |

成片与质检证据已归档在 [GitHub Release · promo-v2-2026.12.29](https://github.com/Xavier-Trump/smart-supply-chain-server/releases/tag/promo-v2-2026.12.29)；仓库只保留轻量源码与制作资产。

规格：1920×1080、30 fps、1260 帧、42.048 秒、H.264 High + AAC 48 kHz 双声道。

## 本地运行

```powershell
cd E:\smart-supply-chain-server\media\promo-v2
npm ci
npm run typecheck
npm run bundle
npm run render
npm run render:nobgm
```

生成静帧：

```powershell
npm run still -- out/qa-final/SupplyChainPromoV2.png --frame=160
```

## 工程结构

- `src/timeline.ts`：拍网格、六个镜头区间、BGM 起点与 42 秒总长
- `src/sound.ts`：18 条 SFX 的相对钉帧表
- `src/Main.tsx`：六镜编排与 BGM/SFX 音频层
- `src/shots/`：六个镜头组件，文案与颜色均通过 props 开放
- `src/workbench.ts`：ShotCraft Workbench 多轨清单
- `public/textures/live/`：真实工作台与流程图素材
- `public/audio/bgm.mp3`：Cat Walk · Arulo · Mixkit Stock Music Free License
- `public/audio/sfx/`：9 个 Freesound CC0 预览 MP3 与来源清单
- `analysis/`：BGM 拍网格、混音响度与渲后拍点回测
- `scripts/`：素材采集、拍点分析、音频回测与单浏览器静帧
- `docs/`：产品简报、设计规范、素材清单、QA 报告与独立终检

## 音频与素材

- BGM：`Cat Walk`，Arulo，Mixkit Stock Music Free License。
- SFX：9 个 Freesound CC0-1.0 预览文件，共 18 个 cue；来源、作者、许可 URL、SHA-256 与能量峰分析见 `public/audio/sfx/audio-manifest.json`、`public/audio/sfx/FREESOUND-CREDITS.md`。
- 产品界面：本地脱敏演示数据与 2× 真实页面截图，详见 `docs/ASSET-MANIFEST.md`。
