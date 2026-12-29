# QA Report · 智慧供应链静默配乐版 V2

复核日期：2026-12-29（本地时间）。本报告记录终版 `out/promo.mp4` 与 `out/promo-nobgm.mp4` 的实测数据；所有交付音频与视频文件均在本地生成。

## 1. 成片规格与哈希

| 文件 | 说明 | 大小 | SHA-256 |
|---|---|---:|---|
| `out/promo.mp4` | 带 BGM，保留 18 条 SFX，无旁白 | 12,034,504 B | `ef0707e1af6e992a0ddcf6cf265e189a42d14a8fa52f07362ce5bbdfc4cd8581` |
| `out/promo-nobgm.mp4` | 无 BGM，保留 18 条 SFX，无旁白 | 12,034,504 B | `e83def5e841443feaf6f272d7aafbb26b8811da8002972ee5ea4e99e44a6748c` |

- 规格：1920×1080、30 fps、1260 帧、42.048 秒、H.264 High + AAC-LC 48 kHz stereo。
- 视频码率约 2005 kb/s，音频约 317 kb/s，容器总码率约 2329 kb/s。
- 两版视频流 packet MD5 相同：`MD5=fc0f73e630d8b7e04b0734c756190983`；解码后的 1260 帧 framemd5 全部一致。
- 无 BGM 版由带 BGM 版视频流与原始无 BGM 渲染的独立音轨无损 remux。
- 原始证据：`out/qa-final/media-hashes.json`、`promo-video.framemd5`、`promo-nobgm-video.framemd5`。

## 2. 配乐与拍点

- BGM：`Cat Walk` — Arulo，Mixkit Stock Music Free License。
- 分析脚本：`scripts/analyze_bgm.py`；结果：`analysis/beat_data.json`、`analysis/grid_drift.json`。
- 拟合：`BPM = 129.9946`，`T = 0.4615577667 s`，`t0 = 0.7084993590 s`，最大残差 `9.17 ms`。
- 使用区段：源拍 37–128，共 91 拍，42.0 秒；镜头切点 `0 / 193 / 360 / 567 / 789 / 1010 / 1260`，对应拍号 `0 / 14 / 26 / 41 / 57 / 73 / 91`。
- 渲后交叉相关：BGM 输出滞后 `2032 samples = 0.042333 s = 1.27 f`，相关系数 `0.9535`。
- 7 个镜头切点相对真实拍点的最大误差 `0.7084 f`，全部小于 1 帧（规范要求 ≤3f，理想 ≤1.5f）。
- 输出混音 beat-track 拟合 BPM `129.997`，检测 89 拍。
- 原始证据：`analysis/beat_sync_report.json`。

## 3. 音频电平与音效

| 项目 | 带 BGM | 无 BGM |
|---|---:|---:|
| Integrated loudness | -18.2 LUFS | -23.0 LUFS |
| Loudness range | 4.9 LU | 13.5 LU |
| True peak | -1.8 dBFS | -3.4 dBFS |
| Clipping | 无 | 无 |

- 参考片 `agenthub-promo.mp4` 实测为 -18.3 LUFS、LRA 4.9 LU、True peak -1.8 dBFS；本片带 BGM 版与其电平结构基本一致。
- 输出音轨偏移探针 6 条：中位 `2048 samples = 1.28 f`，配置常量 `1.2755 f`，最大残差 `0.3788 f`（带 BGM）/ `0.3813 f`（无 BGM），均 <0.5f。
- 18/18 条 SFX 均可从终版混音恢复；带 BGM 版最小相关 `0.1589`，最小峰值高于局部床层 RMS `6.71 dB`，最小 SFX 峰值 `-11.6 dBFS`；无 BGM 版最小相关 `0.5118`。
- 9 个 Freesound 文件均为 CC0-1.0 预览 MP3；来源、作者、页面、许可、SHA-256 与 10ms 能量峰分析见 `public/audio/sfx/audio-manifest.json` 与 `FREESOUND-CREDITS.md`。
- 原始证据：`analysis/loudness_report.json`、`out/qa-final/audio-offset-report-bgm.json`、`audio-offset-report-nobgm.json`。
- 验证边界：全部音频结论来自解码、匹配滤波、电平与频谱/拍点测量；未进行人工盲听，主观听感留给用户判断。

## 4. 画面、信息完整性与可读性

- 六镜结构：S1 聚光开场、S2 采购申请四行嵌入、S3 4 大模块 24 项功能、S4 真实流程图检视（自定义 `flow-path-inspection`，不冒称 Gallery 卡复刻）、S5 并行审批汇流、S6 发布会合影。
- S3 功能数量核对：系统管理 8 + 系统监控 7 + 系统工具 1 + 流程管理 8 = 24；「流程管理」8 项保持单列，选中「流程定义」。
- S5 业务时序：财务核算约 f851 通过，中心保持上锁并显示「等待采购复核 · 1 / 2」；采购复核约 f891 通过后显示「全部通过 · 汇合中」；四路汇流完成约 f943 后切换为「全部通过 · 汇合放行 / 审批完成」。
- S5 汇流节点缩放已修复 `lerp` 参数顺序：f900 / f912 / f924 / f930 / f942 / f948 连续抽帧未见超大节点，四枚小节点按 50 → 18 → 0 沿真实曲线缩入汇合点；Workbench 实时预览与导出链路均复核。
- 主标题、功能条目、镜头说明、审批状态、节点统计、品牌副行、署名与 CTA 均使用 32px 及以上字号；小于 32px 的文字限于装饰眉题、序号、顶部元信息、重复显示的申请编号缩略值（另有 43px 主行）与收尾缩略卡纹理。
- 480px 宽缩小检查：`out/qa-final/480-*.png` 与 `mobile-480-check.png`。开场标题、24 项菜单、流程步骤、并行等待状态、收尾品牌与 GitHub 地址均可辨读。
- 镜头落定窗口：
  - S1 卡片 f146 落地，落地光 f168 收尽，余下 25f 画面元素稳定；
  - S2 f96 后完全静止约 2.4 秒；
  - S3 f178 后完全静止约 1.0 秒；
  - S4 f172 后完全静止约 1.7 秒；
  - S5 f184 后完全静止约 1.3 秒；
  - S6 镜头推近 f158 收尽，品牌内容稳定至尾帧约 3.1 秒，仅保留环境金尘微动。
- 确定性检查：`src` 中无 `Math.random`、`Date.now`、`new Date`、定时器或运行时网络依赖。

## 5. 工作台与无损拆解

- 工作台地址：`http://localhost:5198/?import=project`，通过 `video-shotcraft` 的 `open.mjs` 链接本工程。
- 工作台检查：6 个镜头、1 条 BGM、18 条 SFX、0 个 console error、0 个 page error；见 `out/qa-final/workbench-check.json` 与 `docs/workbench-check.png`。
- `parity.mjs` 检查全片关键帧并重点覆盖 S5 汇流中间态 f900 / f912 / f924 / f930 / f942 / f948：全部 `0 / 2,073,600` 差异像素，最大通道差 `0`；见 `out/qa-final/parity.log`。

## 6. 素材与数据边界

- 产品界面来自本地项目已有真实 2× 截图，界面昵称固定为「演示用户」。
- 演示采购数据：华东仓、16 台手持式条码扫描器、预算 ¥12,800、申请编号 `PO-20261229-016`。
- 未使用真实客户、员工、账号密码、密钥、生产地址或实时生产数据。
- 参考片只用于结构与节奏研究；本片没有复用 AgentHub 的产品截图、Logo 或素材。

## 7. 验证边界

- 音频未做人工盲听；自动化测量确认了电平、拍点、SFX 可恢复度与双版本差异，不等同于主观听感评审。
- 画面质量通过最终编码抽帧、接触表、480px 缩小检查、逐帧哈希与工作台 parity 验证；没有对每一帧逐张肉眼检查，但每个镜头覆盖入场、动作峰值与落定状态。交付后根据用户截图补查 S5 汇流中间帧，定位并修正了 `ApprovalConverge.tsx` 中节点与涟漪半径的 `lerp` 参数顺序，随后重渲终版并重新核验。
- 修复前独立审查见 `docs/final-review-independent.md`；修复后独立复核见 `docs/final-review.md`，结论为通过客观项终检，A7 人工听审仍未完成并保留为“无法验证”。
