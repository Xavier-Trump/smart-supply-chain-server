// Workbench manifest —— 时间表、字幕、SFX 全部从 timeline.ts / Main.tsx 同源派生。
// 节奏常量（错峰、缓动、镜头运动）固定在组件内；只开放文案、颜色与少量视觉强度。
import type { FC } from 'react';
import { PromoMain } from './sc/Main';
import {
  BGM,
  CAPTIONS,
  SFX,
  SHOTS,
  TOTAL,
  FPS,
  WIDTH,
  HEIGHT,
} from './sc/timeline';
import { CaptionStrip, CAPTION_DEFAULTS } from './sc/components/CaptionStrip';
import { RequestScene, REQUEST_SCENE_DEFAULTS } from './sc/scenes/RequestScene';
import { QuestionScene, QUESTION_SCENE_DEFAULTS } from './sc/scenes/QuestionScene';
import { DashboardScene, DASHBOARD_SCENE_DEFAULTS } from './sc/scenes/DashboardScene';
import { FunctionsScene, FUNCTIONS_SCENE_DEFAULTS } from './sc/scenes/FunctionsScene';
import { WorkflowScene, WORKFLOW_SCENE_DEFAULTS } from './sc/scenes/WorkflowScene';
import { ApprovalScene, APPROVAL_SCENE_DEFAULTS } from './sc/scenes/ApprovalScene';
import { BrandScene, BRAND_SCENE_DEFAULTS } from './sc/scenes/BrandScene';

type Field = Record<string, unknown> & { type: string; key: string; label: string; default: unknown };
const text = (key: string, label: string, def: string): Field => ({
  type: 'text',
  key,
  label,
  default: def,
});
const textarea = (key: string, label: string, def: string): Field => ({
  type: 'textarea',
  key,
  label,
  default: def,
});
const color = (key: string, label: string, def: string): Field => ({
  type: 'color',
  key,
  label,
  default: def,
});
const slider = (
  key: string,
  label: string,
  def: number,
  min: number,
  max: number,
  step = 1,
  unit?: string,
): Field => ({
  type: 'slider',
  key,
  label,
  default: def,
  min,
  max,
  step,
  ...(unit ? { unit } : {}),
});
const select = (key: string, label: string, def: string, options: { value: string; label: string }[]): Field => ({
  type: 'select',
  key,
  label,
  default: def,
  options,
});

const SCHEMAS = {
  request: [
    text('brandName', '品牌名', REQUEST_SCENE_DEFAULTS.brandName),
    text('requestNo', '申请编号', REQUEST_SCENE_DEFAULTS.requestNo),
    text('location', '申请地点 / 类型', REQUEST_SCENE_DEFAULTS.location),
    text('itemTitle', '采购事项', REQUEST_SCENE_DEFAULTS.itemTitle),
    text('quantityLabel', '数量标签', REQUEST_SCENE_DEFAULTS.quantityLabel),
    text('quantityValue', '数量值', REQUEST_SCENE_DEFAULTS.quantityValue),
    text('budgetLabel', '预算标签', REQUEST_SCENE_DEFAULTS.budgetLabel),
    text('budgetValue', '预算值', REQUEST_SCENE_DEFAULTS.budgetValue),
    text('tag', '底部说明', REQUEST_SCENE_DEFAULTS.tag),
    text('sideLine1', '右侧注记上行', REQUEST_SCENE_DEFAULTS.sideLine1),
    text('sideLine2', '右侧注记下行', REQUEST_SCENE_DEFAULTS.sideLine2),
    color('requestInk', '卡片文字色', REQUEST_SCENE_DEFAULTS.requestInk),
    color('requestAccent', '卡片强调色', REQUEST_SCENE_DEFAULTS.requestAccent),
    color('requestHighlight', '预算数字色', REQUEST_SCENE_DEFAULTS.requestHighlight),
  ],
  question: [
    text('brandName', '品牌名', QUESTION_SCENE_DEFAULTS.brandName),
    text('requestNo', '申请编号', QUESTION_SCENE_DEFAULTS.requestNo),
    text('location', '收束前申请地点', QUESTION_SCENE_DEFAULTS.location),
    text('itemTitle', '收束前采购事项', QUESTION_SCENE_DEFAULTS.itemTitle),
    text('quantityValue', '收束前数量', QUESTION_SCENE_DEFAULTS.quantityValue),
    text('budgetValue', '预算值', QUESTION_SCENE_DEFAULTS.budgetValue),
    text('compactSummary', '流程节点摘要', QUESTION_SCENE_DEFAULTS.compactSummary),
    text('questionKicker', '问句眉题', QUESTION_SCENE_DEFAULTS.questionKicker),
    text('questionLead', '问句第一行', QUESTION_SCENE_DEFAULTS.questionLead),
    text('questionAccent', '问句金色关键词', QUESTION_SCENE_DEFAULTS.questionAccent),
    text('questionTail', '问句尾词', QUESTION_SCENE_DEFAULTS.questionTail),
    color('accent', '节点强调色', QUESTION_SCENE_DEFAULTS.accent),
    color('highlight', '预算数字色', QUESTION_SCENE_DEFAULTS.highlight),
  ],
  dashboard: [
    color('emphasisColor', '区域点亮描边', DASHBOARD_SCENE_DEFAULTS.emphasisColor),
    slider('dimOpacity', '底图压暗强度', DASHBOARD_SCENE_DEFAULTS.dimOpacity, 0.15, 0.7, 0.01),
    slider('pushScale', '全亮后推近比例', DASHBOARD_SCENE_DEFAULTS.pushScale, 1, 1.04, 0.001),
  ],
  functions: [
    text('eyebrow', '眉题', FUNCTIONS_SCENE_DEFAULTS.eyebrow),
    text('title', '标题（数字自动强调）', FUNCTIONS_SCENE_DEFAULTS.title),
    text('summaryValue', '右上数字', FUNCTIONS_SCENE_DEFAULTS.summaryValue),
    text('summaryNote', '右上说明', FUNCTIONS_SCENE_DEFAULTS.summaryNote),
    textarea('menuData', '菜单数据（每行：模块|英文|条目1,条目2…）', FUNCTIONS_SCENE_DEFAULTS.menuData),
    text('selectedItem', '最终选中入口', FUNCTIONS_SCENE_DEFAULTS.selectedItem),
    color('accent', '主强调色', FUNCTIONS_SCENE_DEFAULTS.accent),
  ],
  workflow: [
    text('eyebrow', '眉题', WORKFLOW_SCENE_DEFAULTS.eyebrow),
    text('titleLead', '标题前半', WORKFLOW_SCENE_DEFAULTS.titleLead),
    text('titleAccent', '标题强调后半', WORKFLOW_SCENE_DEFAULTS.titleAccent),
    text('brandName', '右上品牌名', WORKFLOW_SCENE_DEFAULTS.brandName),
    text('flowName', '流程名称', WORKFLOW_SCENE_DEFAULTS.flowName),
    text('publishedLabel', '发布状态', WORKFLOW_SCENE_DEFAULTS.publishedLabel),
    text('autoLayoutLabel', '自动布局按钮', WORKFLOW_SCENE_DEFAULTS.autoLayoutLabel),
    text('zoomLabel', '缩放比例', WORKFLOW_SCENE_DEFAULTS.zoomLabel),
    text('exportLabel', '导出按钮', WORKFLOW_SCENE_DEFAULTS.exportLabel),
    text('submitLabel', '起点标签', WORKFLOW_SCENE_DEFAULTS.submitLabel),
    text('departmentLabel', '部门节点', WORKFLOW_SCENE_DEFAULTS.departmentLabel),
    text('financeLabel', '财务节点', WORKFLOW_SCENE_DEFAULTS.financeLabel),
    text('purchaseLabel', '采购节点', WORKFLOW_SCENE_DEFAULTS.purchaseLabel),
    text('finishLabel', '终点标签', WORKFLOW_SCENE_DEFAULTS.finishLabel),
  ],
  approval: [
    text('eyebrow', '眉题', APPROVAL_SCENE_DEFAULTS.eyebrow),
    text('titleLead', '标题前半', APPROVAL_SCENE_DEFAULTS.titleLead),
    text('titleHighlight', '标题金色关键词', APPROVAL_SCENE_DEFAULTS.titleHighlight),
    text('titleTail', '标题后半', APPROVAL_SCENE_DEFAULTS.titleTail),
    text('brandName', '右上品牌名', APPROVAL_SCENE_DEFAULTS.brandName),
    text('flowName', '流程名称', APPROVAL_SCENE_DEFAULTS.flowName),
    text('departmentLabel', '部门节点', APPROVAL_SCENE_DEFAULTS.departmentLabel),
    text('financeLabel', '财务节点', APPROVAL_SCENE_DEFAULTS.financeLabel),
    text('purchaseLabel', '采购节点', APPROVAL_SCENE_DEFAULTS.purchaseLabel),
    text('finishLabel', '完成节点', APPROVAL_SCENE_DEFAULTS.finishLabel),
    text('waitChip', '等待汇合提示', APPROVAL_SCENE_DEFAULTS.waitChip),
    text('unlockedChip', '放行提示', APPROVAL_SCENE_DEFAULTS.unlockedChip),
    text('noteParallelLead', '说明一标签', APPROVAL_SCENE_DEFAULTS.noteParallelLead),
    text('noteParallel', '说明一正文', APPROVAL_SCENE_DEFAULTS.noteParallel),
    text('noteConditionLead', '说明二标签', APPROVAL_SCENE_DEFAULTS.noteConditionLead),
    text('noteCondition', '说明二正文', APPROVAL_SCENE_DEFAULTS.noteCondition),
  ],
  brand: [
    text('wordmark', '中文九字字标', BRAND_SCENE_DEFAULTS.wordmark),
    text('tagline', '金色标语', BRAND_SCENE_DEFAULTS.tagline),
    color('gold', '品牌金', BRAND_SCENE_DEFAULTS.gold),
  ],
  caption: [
    text('text', '解说文案', ''),
    slider('bottom', '底距', CAPTION_DEFAULTS.bottom, 8, 120, 1, 'px'),
    slider('fontSize', '字号', CAPTION_DEFAULTS.fontSize, 30, 72, 1, 'px'),
    select('tone', '字幕底色', CAPTION_DEFAULTS.tone, [
      { value: 'dark', label: '深青暗底 · 白字' },
      { value: 'light', label: '浅灰亮底 · 墨字' },
    ]),
  ],
};

const shot = <T extends Record<string, unknown>>(
  id: keyof typeof SHOTS,
  label: string,
  component: FC<Partial<T>>,
  defaults: T,
  schema: Field[],
  accent: string,
) => ({
  id,
  label,
  from: SHOTS[id].from,
  duration: SHOTS[id].duration,
  component: component as FC<Record<string, unknown>>,
  props: { ...defaults },
  schema,
  cardId: id,
  cardName: label,
  accent,
});

export const WORKBENCH = {
  name: '旧版产品宣传片（2026-12-29）',
  fps: FPS,
  width: WIDTH,
  height: HEIGHT,
  total: TOTAL,
  background: '#071f20',
  shots: [
    shot('request', 'S1 采购申请 · 聚光主角卡', RequestScene, REQUEST_SCENE_DEFAULTS, SCHEMAS.request, '#f7c43b'),
    shot('question', 'S2 这笔申请走到哪一步', QuestionScene, QUESTION_SCENE_DEFAULTS, SCHEMAS.question, '#168372'),
    shot('dashboard', 'S3 工作台 · 真实页面点亮', DashboardScene, DASHBOARD_SCENE_DEFAULTS, SCHEMAS.dashboard, '#168372'),
    shot('functions', 'S4 四大模块 · 24 个功能入口', FunctionsScene, FUNCTIONS_SCENE_DEFAULTS, SCHEMAS.functions, '#13786b'),
    shot('workflow', 'S5 流程定义 · 级联搭建', WorkflowScene, WORKFLOW_SCENE_DEFAULTS, SCHEMAS.workflow, '#168372'),
    shot('approval', 'S6 并行审批 · 全部通过才放行', ApprovalScene, APPROVAL_SCENE_DEFAULTS, SCHEMAS.approval, '#e47f32'),
    shot('brand', 'S7 品牌字标 lockup', BrandScene, BRAND_SCENE_DEFAULTS, SCHEMAS.brand, '#f7c43b'),
  ],
  captions: CAPTIONS.map((c) => ({
    id: c.id,
    label: c.text,
    from: c.from,
    duration: c.duration,
    component: CaptionStrip as FC<Record<string, unknown>>,
    props: {
      text: c.text,
      bottom: CAPTION_DEFAULTS.bottom,
      fontSize: CAPTION_DEFAULTS.fontSize,
      tone: c.tone,
      duration: c.duration,
    },
    schema: SCHEMAS.caption,
    durationProp: 'duration',
    cardId: 'caption',
    cardName: '解说字幕条 · 深青品牌版',
    accent: '#f7c43b',
  })),
  sfx: SFX.map((s) => ({
    from: s.from,
    duration: s.duration,
    src: s.src,
    volume: s.volume,
    label: s.label,
  })),
  bgm: [
    {
      from: 0,
      duration: BGM.duration,
      src: BGM.src,
      volume: BGM.volume,
      label: '原创低干扰氛围 BGM',
    },
  ],
  order: ['transitions', 'captions', 'overlays'] as const,
  original: PromoMain as FC<Record<string, unknown>>,
};
