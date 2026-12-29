# 最终复核输入清单

## 模式与约束

- 模式：自主自由创作。
- 用户参考片：`E:\tokendance宣传\out\agenthub-promo.mp4`（42 秒、无旁白、配乐驱动）。
- 用户要求：参考该片继续制作一版新的产品宣传片，不要旁白，仅用配乐；旧版成片保留。

## 交付成片

- `out/promo.mp4`：带 BGM，保留 18 条 SFX，无旁白。
- `out/promo-nobgm.mp4`：无 BGM、保留 18 条 SFX；视频流与主版本完全一致。
- 规格：1920×1080、30 fps、1260 帧、42.048 秒。
- 最终编码抽帧：`out/qa-final/frames/fXXXX.png`。
- 接触表：`out/qa-final/contact-{overview,open,request,functions,workflow,approval,outro}.png`。
- 480px 宽移动端可读性：`out/qa-final/480-*.png` 与 `out/qa-final/mobile-480-check.png`。
- 工作台检查：`docs/workbench-check.png`、`out/qa-final/workbench-check.json`。
- 工作台 parity：`out/qa-final/parity.log`（8 帧均 0 差异像素）。

## 产品简报与设计

- 产品简报：`docs/PRODUCT-BRIEF.md`
- 视觉、音乐与完整分镜：`docs/DESIGN_SPEC.md`
- 素材口径：`docs/ASSET-MANIFEST.md`
- 风格样板：`docs/styleframe/index.html`、`docs/styleframes/style-01-opening.png`、`style-02-functions.png`、`style-03-outro.png`

## 功能到镜头映射

| 镜头 | 功能 | Gallery 卡名 / 变体 | Demo TSX |
|---|---|---|---|
| S1 | 工作台开场 | `spotlight-hero-card` | `C:\Users\XavierTrump\.codex\skills\video-shotcraft\demos\opening\spotlight-hero-card\SpotlightHeroCard.tsx` |
| S2 | 采购申请四行 | `row-embed` | `C:\Users\XavierTrump\.codex\skills\video-shotcraft\demos\ui-entrance\row-embed\RowEmbed.tsx` |
| S3 | 4 模块 24 功能入口 | `list-reveal` | `C:\Users\XavierTrump\.codex\skills\video-shotcraft\demos\ui-entrance\list-reveal\ListReveal.tsx` |
| S4 | 流程定义真实画布 | **自定义 `flow-path-inspection`**（无匹配 Gallery 卡，理由见 `DESIGN_SPEC.md`） | `src/shots/WorkflowCanvas.tsx` |
| S5 | 并行审批与汇合放行 | `bezier-source-converge-merge` | `C:\Users\XavierTrump\.codex\skills\video-shotcraft\demos\ui-entrance\bezier-source-converge-merge\BezierSourceConvergeMerge.tsx` |
| S6 | 发布会合影 | `outro-group-photo-launch` | `C:\Users\XavierTrump\.codex\skills\video-shotcraft\demos\outro\outro-group-photo-launch\OutroGroupPhotoLaunch.tsx` |

## 最终分镜

| 镜头 | 帧区间 | 拍号 | 画面与关键动作 | 验收帧 |
|---|---:|---:|---|---|
| S1 Opening | 0–193 | b0–b14 | 深青绿舞台；真实工作台在右侧，光池推闸、抬起悬停、边光扫描、归位；左侧大字“让每一笔采购 / 都有迹可循。” | 20 / 70 / 110 / 160 / 188 |
| S2 Request | 193–360 | b14–b26 | 薄荷白申请板；四行字段由空中收平嵌入：编号、采购事项、数量 16 台、预算 ¥12,800；底注数据胶囊 | 220 / 270 / 320 / 345 |
| S3 Functions | 360–567 | b26–b41 | 4 列菜单逐列找位并轻漂移；8 + 7 + 1 + 8 = 24 项全部单列；最后选中“流程定义” | 390 / 450 / 510 / 555 |
| S4 Workflow | 567–789 | b41–b57 | 真实 `flow-diagram.png` 画板入镜；青绿主线依次点亮提交、部门、并行分支、汇合、完成；选中状态显示校验通过 | 590 / 650 / 720 / 770 |
| S5 Approval | 789–1010 | b57–b73 | 四张来源卡、四条贝塞尔曲线；财务先通过后中心保持上锁并显示“等待采购复核 · 1 / 2”；采购通过后显示“全部通过 · 汇合中”，四枚小节点沿曲线 50→18→0 缩入，最终解锁居中 | 830 / 880 / 900 / 912 / 924 / 930 / 942 / 948 / 990 |
| S6 Outro | 1010–1260 | b73–b91 | 真实工作台/流程图/详情截图与功能卡四方飞入；品牌图标、智慧供应链字标、标语、GitHub 地址、署名依次落定；舞台光与暖金粒子 | 1040 / 1090 / 1160 / 1245 |

## 音频与拍点证据

- BGM 源：`public/audio/bgm.mp3`（Cat Walk，Arulo，Mixkit Stock Music Free License）。
- SFX：`public/audio/sfx/` 9 个 Freesound CC0 文件、18 条 cue。
- 拍网格：`analysis/beat_data.json`、`analysis/grid_drift.json`。
- 渲后拍点回测：`analysis/beat_sync_report.json`。
- 音频偏移与 cue 恢复：`out/qa-final/audio-offset-report-bgm.json`、`audio-offset-report-nobgm.json`。
- 响度：`analysis/loudness_report.json`。
- 成片哈希与流一致性：`out/qa-final/media-hashes.json`。

## 审查基准

- `C:\Users\XavierTrump\.codex\skills\video-shotcraft\references\final-review.md`
- `C:\Users\XavierTrump\.codex\skills\video-shotcraft\references\aesthetic-rules.md`
