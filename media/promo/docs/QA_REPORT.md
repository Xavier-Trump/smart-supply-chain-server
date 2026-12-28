# QA Report · 智慧供应链管理系统宣传片

复核日期：2026-12-29（本地时间）。
结论：最终成片通过交付前技术与视觉复核；原独立终检的 5 项必须修复已全部闭环。本轮全程本地渲染，未调用 GPT/DeepSeek/付费视频 API。

> 归档说明：成片与 `out/` 质检文件自 2026-12-29 起归档在 [promo-2026.12.29 Release](https://github.com/Xavier-Trump/smart-supply-chain-server/releases/tag/promo-2026.12.29)。下方以 `out/` 开头的路径对应 `promo-qa-evidence.zip` 内同名路径；`out/promo*.mp4` 与 `out/SupplyChainPromo.png` 为 Release 独立资产，仓库仅保留源码。

## 1. 交付成片与规格

| 文件 | 规格 / 说明 | 大小 | SHA-256 |
|---|---|---:|---|
| `out/promo.mp4` | 带原创 BGM；H.264 + AAC，1920×1080，30fps，1380 帧 | 16,422,611 B | `55C6035B0D35F04B38D3491CD8BBDBE8D880BE1E356DB80EDC1CC8F5B99759F2` |
| `out/promo-nobgm.mp4` | 无 BGM，保留九句旁白与 40 条 SFX；视频流复制自带 BGM 版 | 16,422,612 B | `62E0F6CE8AD120868026770CA48C9909335642A554FDFDC3F335C9C65BC9A767` |

- `ffprobe`：1920×1080、30/1 fps、video 2,529,952 bps、AAC 48,000 Hz 双声道约 317 kbps，容器时长 46.058667 s；视频有效时长 46.000 s。
- 两版分别抽取视频流生成 `out/qa-final/promo-video.framemd5` 与 `promo-nobgm-video.framemd5`：均为 1380 条帧记录，整文件 SHA-256 完全相同：
  `8999E21C41E6CAADFBFBE70021337B59A6035B5176068EC95CF7BE629C870D01`。
- 无 BGM 版由原始无 BGM 渲染提供独立音频流，与带 BGM 版无损 remux。该原始中间文件已在交付后清理，清理前记录的 SHA-256 为
  `72E85D66569EDA79C244B632B306F7B256A77504DED894F0D670496EECBC4BFB`。
- TypeScript：`npm run typecheck` 通过；1280/1920 两轮渲染日志均无 Error/Failed；全片动画源码无随机数和当前时间依赖。

## 2. 音频实测

测量脚本：`scripts/measure_audio_offset.py`；完整逐条结果：`out/qa-final/audio-offset-report.json`。

| 项目 | 带 BGM | 无 BGM |
|---|---:|---:|
| Integrated loudness | -16.4 LUFS | -16.7 LUFS |
| Loudness range | 1.1 LU | 1.6 LU |
| True peak | -2.9 dBFS | -3.7 dBFS |
| Clipping | 无 | 无 |

- 输出音轨偏移：配置 2048 samples = 1.28f；6 条探针中位 2047.5 samples = 1.2797f，范围 1.2706–1.2900f，最大绝对残差 0.43f（<0.5f），`probe_pass=true`。
- 40/40 条 SFX cue 均可从最终混音恢复；最小残差相关 0.165（`workflow-submit`，已由 0.122 提高），最大 1.0；增益比 0.9738–1.0814；无削波。
- 最低 SFX 峰值 -15.68 dBFS（`dashboard-enter`）；峰值相对局部床层 RMS 最低高 1.33 dB（`approval-enter`），属既定轻音效，已保持在全片可恢复范围。
- 带/无 BGM 差分相关：左 0.999629、右 0.999630；相对残差 -31.29 dB，证明两版只在 BGM 上不同。
- SFX 资产现为 8 个 Freesound CC0 HQ MP3 预览（8/8 文件 SHA-256 与 manifest 一致）；原合成 `fs-878247` UI Hover Glass Ping 已从运行清单、署名文件与时间线移除，原 MP3 已删除。15 条相关 cue 改用真实空玻璃杯敲击 `fs-262958` 与小酒杯敲击 `fs-549899`。
- 混音中已提高偏弱 cue：`workflow-submit` 0.30→0.42、`approval-riser` 0.34→0.42、`dashboard-trend` 0.33→0.38、`dashboard-queue` 0.33→0.36、`approval-parallel` 0.29→0.33、`request-lift` 0.32→0.36。

## 3. 视觉、可读性与节奏

- 字号审计：`src/sc/**/*.tsx` 中 52 处数字 `fontSize` 最小 32、最大 76，无低于 32 的自绘文字；真实产品截图内的原始 UI 纹理除外。
- 字幕：默认 60px；≥30 字长句自动降到 56px，九句字幕均不溢出。底部字幕与 S6 说明条无重叠。
- S4：4 列均为单列纵向、共 24 项；「流程管理」8 项单列不拆双列；菜单 44px、序号 32px、行高 68px，容器 96px 常速漂移在局部 f216 结束。`out/qa-final/functions-f700-480w.png` 在 480px 宽仍可读出菜单项与字幕。
- S1 落定后静止 30f（1.0s）；S3 静止 31f（1.03s）；S4 静止 33f（1.1s）；S5 静止 33f（1.1s）；S6 末态稳定后至切镜约 38–39f（约 1.3s）；S7 保持 >2.5s。
- S6 四来源贝塞尔汇流已落地：4 张来源卡、4 条错峰 draw-on 三次贝塞尔曲线、带彗尾数据包、节点沿真实曲线滑入并 48→16→0 三段加速缩小、完成后反向擦除并平移居中，末态只留白瓷 dog 徽章与“审批完成 / 全部通过 · 汇合放行”。
- 业务时序：f132–146 财务先通过；f146–238 中心保持上锁并显示“等待采购复核 · 1 / 2”，采购仍未完成；f220–234 采购通过；f238–286 才四路汇合；f278 后才切换 dog 徽章，因此未提前放行。
- 关键帧人工检查：`out/qa-final/contact-overview.png`、`contact-approval.png`、`contact-functions.png` 与原始抽帧；未见文字溢出、遮挡、缺字、图片占位或甩尾残影。原始抽帧目录 `out/qa-final/frames/` 已在交付后清理，接触表仍保留。
- 真实页面截图由 `scripts/capture_ui.py` 重新采集，右上角昵称固定为“演示用户”；其余审批记录姓名为本地 fixture 演示数据，无真实客户资料、密码、密钥、内部地址或生产业务数据。

## 4. 工作台与无损校验

- 工作台：`http://localhost:5198/?import=project`，由 video-shotcraft `open.mjs` 启动；截图 `docs/workbench-check.png`。
- Playwright 复核 `out/qa-final/workbench-check.json`：6 条轨、7 个镜头（合计 1380 帧）、9 条字幕、40 条 SFX、1 条 BGM；0 console error、0 page error；导出按钮与项目名可见。
- `parity.mjs` 对比 170、252、384、720、850、1100、1174、1233、1378 共 9 帧，`ProjImported` 与 `ProjOriginal` 均为 **0/2,073,600 差异像素，最大通道差 0**；日志 `out/qa-final/parity.log`。

## 5. 旧片保护与交付后清理

质检阶段以下此前工程均未改动，最新文件修改时间仍在 2026-12-27。交付后经用户批准，旧实验工程及本轮明确淘汰的缓存、依赖和中间产物已删除，当前仅保留迁入 `media/promo` 的本工程：

| 工程 | 文件数 | 最新文件时间 | 代表产物 |
|---|---:|---|---|
| `hybrid48` | 35 | 2026-12-27 20:26:44 | `Smart-Supply-Chain-48-Sound-v2.mp4` |
| `hybrid` | 14 | 2026-12-27 18:56:18 | `Smart-Supply-Chain-Hybrid.mp4` |
| `film3d` | 36 | 2026-12-27 18:48:58 | `__pycache__/studio.cpython-313.pyc` |
| `blender-demo` | 10 | 2026-12-27 18:03:54 | `East-Hub-3D.mp4` |
| `preview` | 4 | 2026-12-27 17:24:51 | `capture.py` |

## 6. 验证边界

- 音频完成了电平、真峰、偏移、40 cue 恢复与两版差分测量；未做人工盲听，因此“主观听感”不由脚本替用户判定。
- 修复前的干净上下文独立终检原文保存在 `docs/final-review-deepseek.md`，本轮未重新调用外部模型；`docs/final-review.md` 是对原意见的逐项闭环与制作方修复后复核，不冒充第二次独立模型审查。
- 成片无版本审批系统；“旧项目未改”依据质检阶段的文件系统最新时间与文件列表核对；交付后已按用户批准清理旧实验目录。
