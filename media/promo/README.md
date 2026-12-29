# 旧版产品宣传片（2026-12-29）

本目录保存 46 秒旧版配音宣传片的轻量 Remotion 工程、脚本、配音字幕与质检记录。最终成片及渲染质检产物归档在 [GitHub Release](https://github.com/Xavier-Trump/smart-supply-chain-server/releases/tag/promo-2026.12.29)，仓库不保存 `out/` 成片、渲染结果或生成的混音 WAV。渲染入口为 `src/index.ts`，Composition ID 为 `SupplyChainPromo`。

## 成片

| 文件 | 说明 |
|---|---|
| [promo.mp4](https://github.com/Xavier-Trump/smart-supply-chain-server/releases/download/promo-2026.12.29/promo.mp4) | 带原创 BGM，保留九句旁白与 40 条音效 |
| [promo-nobgm.mp4](https://github.com/Xavier-Trump/smart-supply-chain-server/releases/download/promo-2026.12.29/promo-nobgm.mp4) | 无 BGM 版，保留旁白与音效 |
| [SupplyChainPromo.png](https://github.com/Xavier-Trump/smart-supply-chain-server/releases/download/promo-2026.12.29/SupplyChainPromo.png) | 封面静帧 |
| [promo-qa-evidence.zip](https://github.com/Xavier-Trump/smart-supply-chain-server/releases/download/promo-2026.12.29/promo-qa-evidence.zip) | 接触表、音轨报告、渲染日志、帧哈希与工作台检查结果 |

两版成片均为 1920×1080、30 fps、1380 帧，视频编码 H.264，音频编码 AAC 48 kHz 双声道。

## 本地重现

从仓库根目录执行。仓库不提交 `node_modules`、`out/`、`public/audio/bgm.wav` 与 `public/audio/voice-mix.wav`，它们都由依赖安装、脚本或渲染命令在本地生成。

```powershell
cd media/promo
npm ci
python -m pip install -r scripts/requirements.txt
python scripts/build_voice.py
python scripts/build_bgm.py
npm run typecheck
npm run dev
npm run render
npm run render:nobgm
```

`build_voice.py` 由九句旁白素材生成 `voice-mix.wav` 和字幕时间表；`build_bgm.py` 读取该混音并合成 `bgm.wav`。生成封面静帧：

```powershell
npm run still -- out/SupplyChainPromo.png
```

## 工程结构

- `src/sc/timeline.ts`：镜头、字幕、旁白与 40 条音效的统一时间表
- `src/sc/scenes/`：七个镜头组件
- `src/sc/components/`：采购申请卡、字幕条等复用组件
- `src/sc/theme.tsx`、`ui-tokens.json`、`ui-layout.json`：视觉与布局参数
- `src/workbench.ts`：动效工作台多轨编辑清单
- `public/textures/live/`：2× 真实页面截图素材
- `public/audio/`：九句旁白原声与 8 个 CC0 音效资产；混音 WAV 由脚本生成
- `fixtures/`：本地演示数据与 BPMN 示例

## 脚本与素材

| 脚本 | 用途 |
|---|---|
| `scripts/capture_ui.py` | 采集真实产品页面与 2× 截图素材 |
| `scripts/build_voice.py` | 生成九句中文旁白混音与字幕时间表 |
| `scripts/build_bgm.py` | 合成原创 BGM |
| `scripts/measure_audio_offset.py` | 测量音轨偏移、响度与音效可恢复度 |

音效来源、作者、许可与文件哈希记录在 `public/audio/sfx/FREESOUND-CREDITS.md` 和 `public/audio/sfx/audio-manifest.json`。

## 文档与质检

- [设计规范](docs/DESIGN_SPEC.md)
- [复核输入清单](docs/REVIEW_INPUTS.md)
- [配音字幕](docs/voiceover.srt)
- [QA 报告](docs/QA_REPORT.md)
- [终检修复闭环](docs/final-review.md)
- [修复前独立终检原文](docs/final-review-deepseek.md)

`out/qa-final/` 对应的接触表、音轨偏移报告、渲染日志、帧哈希与工作台校验结果已归档到 Release 的 `promo-qa-evidence.zip`。文档中保留的 `out/` 路径用于说明证据包内部结构。
