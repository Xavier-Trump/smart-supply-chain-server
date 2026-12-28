# 最终交付与复核输入清单

> 归档说明：`out/qa-final/frames/`、`out/qa-final/holds/`、原始无 BGM 渲染、`out/review-refs/` 等中间与对比素材已清理。下文保留当时的复核输入名称作为记录；成片与接触表等 `out/` 产物自 2026-12-29 起归档在 [promo-2026.12.29 Release](https://github.com/Xavier-Trump/smart-supply-chain-server/releases/tag/promo-2026.12.29)，源码、脚本和质检文档仍在本目录及 `docs/`。

## 审查模式

- 模式：自主自由创作。
- 依据：`E:\skills\video-shotcraft\references\final-review.md` 与
  `E:\skills\video-shotcraft\references\aesthetic-rules.md`。
- 修复前的独立终检原文保存在 `docs/final-review-deepseek.md`；逐项闭环与修复后制作方复核见
  `docs/final-review.md` 与 `docs/QA_REPORT.md`。本轮未再调用外部模型。

## 成片

- `out/promo.mp4`：带原创低干扰 BGM，保留旁白与 40 条 SFX。
- `out/promo-nobgm.mp4`：无 BGM，保留旁白与 40 条 SFX；与带 BGM 版使用同一视频流。
- 规格：1920×1080，30 fps，1380 帧，46.0587 s（视频 46.000 s），H.264 + AAC 48 kHz stereo。
- 最终编码抽帧：`out/qa-final/frames/fXXXX.png`（交付后已清理）。
- 每镜接触表：`out/qa-final/contact-{request,question,dashboard,functions,workflow,approval,brand}.png`。
- 总览：`out/qa-final/contact-overview.png`。
- 480px 宽菜单可读性复查：`out/qa-final/functions-f700-480w.png`。
- 工作台无损校验：`out/qa-final/parity.log`（9 帧均为 0 差异像素）。
- 工作台浏览器检查：`out/qa-final/workbench-check.json`、`docs/workbench-check.png`。

## 产品简报与必须展示

- 产品：智慧供应链管理系统。
- 核心场景：华东仓采购 16 台手持式条码扫描器，预算 ¥12,800。
- 核心用户：仓储、财务、采购等企业审批与管理人员。
- 必须展示：工作台最新待办与办理趋势；4 大模块 24 个功能入口；
  流程定义可视化；财务核算与采购复核并行，同级全部通过后才汇合放行。
- 用户纠偏：功能矩阵四列均为单列纵向菜单，右侧「流程管理」8 项不得排成两列。
- 数据口径：固定本地脱敏演示数据，无客户个人信息、账号、密钥、内部地址或实时生产数据。

## 视觉基准

- 设计规范、功能到镜头映射、分镜、素材口径：`docs/DESIGN_SPEC.md`。
- 风格样板：`docs/styleframe-a.png`、`docs/styleframe-b.png`、`docs/styleframe-c.png`。
- 品牌 tokens：`src/sc/theme.tsx`、`src/sc/ui-tokens.json`。
- 真实产品页面素材：`public/textures/live/dashboard-flow.png` 等 2× 本地截图；页面右上角固定脱敏昵称为“演示用户”。

## 镜头卡与 Gallery 输入

| 镜头 | Card / style-key | 精确 demo 源码 | 卡片文档 | Gallery 参考接触表 |
|---|---|---|---|---|
| S1 | `spotlight-hero-card` | `E:\skills\video-shotcraft\demos\opening\spotlight-hero-card\SpotlightHeroCard.tsx` | `references/shots/opening/spotlight-hero-card.md` | `out/review-refs/contact-spotlight-hero-card.png` |
| S3 | `wall-reveal-moves` · `bento-light-up` | `E:\skills\video-shotcraft\demos\ui-entrance\wall-reveal-moves\BentoLightUp.tsx` | `references/shots/ui-entrance/wall-reveal-moves.md` | `out/review-refs/contact-bento-light-up.png` |
| S4 | `list-reveal` | `E:\skills\video-shotcraft\demos\ui-entrance\list-reveal\ListReveal.tsx` | `references/shots/ui-entrance/list-reveal.md` | `out/review-refs/contact-list-reveal.png` |
| S5 | `canvas-materialize-moves` · `diagram-cascade` | `E:\skills\video-shotcraft\demos\interaction\canvas-materialize-moves\DiagramCascadeBuild.tsx` | `references/shots/interaction/canvas-materialize-moves.md` | `out/review-refs/contact-diagram-cascade.png` |
| S6 | `bezier-source-converge-merge` | `E:\skills\video-shotcraft\demos\ui-entrance\bezier-source-converge-merge\BezierSourceConvergeMerge.tsx` | `references/shots/ui-entrance/bezier-source-converge-merge.md` | `out/review-refs/contact-bezier-source-converge-merge.png` |
| S7 | `logo-shrink-wordmark-lockup` | `E:\skills\video-shotcraft\demos\outro\logo-shrink-wordmark-lockup\LogoShrinkWordmarkLockup.tsx` | `references/shots/outro/logo-shrink-wordmark-lockup.md` | `out/review-refs/contact-logo-shrink-wordmark-lockup.png` |

卡片索引：`E:\skills\video-shotcraft\gallery\api\library.json`。
参考 MP4（从 gallery-media release 发布页只读下载）原位于 `out/review-refs/`，交付后已按用户批准清理。

## 最终分镜、字幕与音频事实

- 帧级分镜：`docs/DESIGN_SPEC.md` §4；单一事实源：`src/sc/timeline.ts`。
- 字幕文本与时间：`docs/voiceover.srt`、`docs/voice-timing.json`。
- 九句旁白沿用用户已确认文本与 Microsoft Xiaoxiao 女声；无新增产品事实。
- BGM：本地 numpy 原创合成 46 s，`public/audio/bgm.wav`，带旁白区间 -6 dB ducking。
- SFX：8 个 Freesound CC0 HQ MP3 预览，40 条 cue；原合成 UI Hover Glass Ping 已移除，
  15 条相关 cue 改为真实玻璃敲击 `fs-262958` 与小酒杯敲击 `fs-549899`。来源、作者、许可、哈希与源分析见
  `public/audio/sfx/audio-manifest.json`、`FREESOUND-CREDITS.md`。
- 输出音轨实测：`out/qa-final/audio-offset-report.json`；探针方法、样本偏移、残差、
  40 cue 可听度与两版音频差均已记录。
- 两版成片：`out/qa-final/promo-video.framemd5` 与 `promo-nobgm-video.framemd5` 各 1380 帧，
  完整 SHA-256 相同（`8999E21C…C870D01`）；`promo-nobgm.mp4` 以带 BGM 版视频流无损封装。
- 工作台无损校验：170、252、384、720、850、1100、1174、1233、1378 共 9 个关键帧
  均为 0/2,073,600 差异像素、最大通道差 0；工作台自动拆解为 7 镜头、9 字幕、40 SFX、1 BGM。

## 交付口径

按 `final-review.md` 的 P/F/V/S/B/D/A/Q 逐项记录：

- 每项给 `✓` / `✗` / `无法验证` 与帧号或文件证据；
- 最后分列「必须修复项」「建议优化项」「无法验证项」；
- `docs/final-review.md` 明确区分“修复前独立终检发现”与“修复后制作方复核证据”，不把制作方复核写成新的独立终检。
