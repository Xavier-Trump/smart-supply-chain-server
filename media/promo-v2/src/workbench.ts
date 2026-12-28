import type { FC } from 'react';
import { SupplyChainPromoV2 } from './Main';
import { ApprovalConverge, APPROVAL_DEFAULTS } from './shots/ApprovalConverge';
import { FunctionsMap, FUNCTIONS_DEFAULTS } from './shots/FunctionsMap';
import { OpeningHero, OPENING_DEFAULTS } from './shots/OpeningHero';
import { OutroLaunch, OUTRO_DEFAULTS } from './shots/OutroLaunch';
import { RequestEmbed, REQUEST_DEFAULTS } from './shots/RequestEmbed';
import { WorkflowCanvas, WORKFLOW_DEFAULTS } from './shots/WorkflowCanvas';
import { SFX_CUES } from './sound';
import {
  BGM_TRACK,
  SHOTS,
  SHOT_DURATIONS,
  TOTAL_FRAMES,
  FPS,
  WIDTH,
  HEIGHT,
} from './timeline';

type Field = Record<string, unknown> & {
  type: string;
  key: string;
  label: string;
  default: unknown;
};

const text = (key: string, label: string, value: string): Field => ({
  type: 'text',
  key,
  label,
  default: value,
});
const textarea = (key: string, label: string, value: string): Field => ({
  type: 'textarea',
  key,
  label,
  default: value,
});
const color = (key: string, label: string, value: string): Field => ({
  type: 'color',
  key,
  label,
  default: value,
});

const SCHEMAS = {
  open: [
    text('eyebrow', '眉题', OPENING_DEFAULTS.eyebrow),
    text('headlineLead', '主标题上行', OPENING_DEFAULTS.headlineLead),
    text('headlineAccent', '主标题强调行', OPENING_DEFAULTS.headlineAccent),
    text('subLead', '副标题上行', OPENING_DEFAULTS.subLead),
    text('subTail', '副标题下行', OPENING_DEFAULTS.subTail),
    text('chipsText', '能力胶囊（逗号分隔）', OPENING_DEFAULTS.chipsText),
    color('accent', '强调色', OPENING_DEFAULTS.accent),
  ],
  request: [
    text('eyebrow', '眉题', REQUEST_DEFAULTS.eyebrow),
    text('headlineLead', '标题前半', REQUEST_DEFAULTS.headlineLead),
    text('headlineAccent', '标题强调后半', REQUEST_DEFAULTS.headlineAccent),
    text('requestNo', '申请编号', REQUEST_DEFAULTS.requestNo),
    text('location', '申请部门', REQUEST_DEFAULTS.location),
    text('descriptor', '申请说明', REQUEST_DEFAULTS.descriptor),
    text('itemTitle', '采购事项', REQUEST_DEFAULTS.itemTitle),
    text('quantityValue', '采购数量', REQUEST_DEFAULTS.quantityValue),
    text('budgetValue', '预算金额', REQUEST_DEFAULTS.budgetValue),
    text('caption', '底部数据条', REQUEST_DEFAULTS.caption),
    color('accent', '强调色', REQUEST_DEFAULTS.accent),
  ],
  functions: [
    text('eyebrow', '眉题', FUNCTIONS_DEFAULTS.eyebrow),
    text('title', '总标题', FUNCTIONS_DEFAULTS.title),
    text('subtitle', '说明', FUNCTIONS_DEFAULTS.subtitle),
    textarea('menuData', '菜单数据', FUNCTIONS_DEFAULTS.menuData),
    text('selectedItem', '选中功能', FUNCTIONS_DEFAULTS.selectedItem),
    color('accent', '强调色', FUNCTIONS_DEFAULTS.accent),
  ],
  workflow: [
    text('eyebrow', '眉题', WORKFLOW_DEFAULTS.eyebrow),
    text('headlineLead', '标题上行', WORKFLOW_DEFAULTS.headlineLead),
    text('headlineAccent', '标题强调行', WORKFLOW_DEFAULTS.headlineAccent),
    text('subtitle', '说明', WORKFLOW_DEFAULTS.subtitle),
    text('steps', '步骤（逗号分隔）', WORKFLOW_DEFAULTS.steps),
    color('accent', '强调色', WORKFLOW_DEFAULTS.accent),
  ],
  approval: [
    text('eyebrow', '眉题', APPROVAL_DEFAULTS.eyebrow),
    text('headlineLead', '标题上行', APPROVAL_DEFAULTS.headlineLead),
    text('headlineAccent', '标题强调行', APPROVAL_DEFAULTS.headlineAccent),
    text('subtitle', '说明', APPROVAL_DEFAULTS.subtitle),
    text('requestLabel', '来源1', APPROVAL_DEFAULTS.requestLabel),
    text('departmentLabel', '来源2', APPROVAL_DEFAULTS.departmentLabel),
    text('financeLabel', '并行来源1', APPROVAL_DEFAULTS.financeLabel),
    text('purchaseLabel', '并行来源2', APPROVAL_DEFAULTS.purchaseLabel),
    text('finishLabel', '完成标题', APPROVAL_DEFAULTS.finishLabel),
    text('lockedChip', '等待状态', APPROVAL_DEFAULTS.lockedChip),
    text('mergingChip', '汇合中状态', APPROVAL_DEFAULTS.mergingChip),
    text('unlockedChip', '放行状态', APPROVAL_DEFAULTS.unlockedChip),
    text('finalNote', '完成说明', APPROVAL_DEFAULTS.finalNote),
    color('accent', '强调色', APPROVAL_DEFAULTS.accent),
  ],
  outro: [
    text('wordmark', '品牌字标', OUTRO_DEFAULTS.wordmark),
    text('brandLine', '英文品牌行', OUTRO_DEFAULTS.brandLine),
    text('tagline', '品牌标语', OUTRO_DEFAULTS.tagline),
    text('url', '地址胶囊', OUTRO_DEFAULTS.url),
    text('byline', '署名', OUTRO_DEFAULTS.byline),
    text('leftPills', '左侧胶囊（逗号分隔）', OUTRO_DEFAULTS.leftPills),
    text('rightPills', '右侧胶囊（逗号分隔）', OUTRO_DEFAULTS.rightPills),
    color('accent', '强调色', OUTRO_DEFAULTS.accent),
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
  duration: SHOT_DURATIONS[id],
  component: component as FC<Record<string, unknown>>,
  props: { ...defaults },
  schema,
  cardId: id,
  cardName: label,
  accent,
});

export const WORKBENCH = {
  name: '智慧供应链管理系统 · 静默配乐版 V2',
  fps: FPS,
  width: WIDTH,
  height: HEIGHT,
  total: TOTAL_FRAMES,
  background: '#061d1e',
  shots: [
    shot('open', 'S1 聚光开场 · 让每一笔采购都有迹可循', OpeningHero, OPENING_DEFAULTS, SCHEMAS.open, '#63d8c4'),
    shot('request', 'S2 采购申请 · 四行嵌入', RequestEmbed, REQUEST_DEFAULTS, SCHEMAS.request, '#168372'),
    shot('functions', 'S3 功能全景 · 4 大模块 24 入口', FunctionsMap, FUNCTIONS_DEFAULTS, SCHEMAS.functions, '#168372'),
    shot('workflow', 'S4 流程定义 · 真实画布检视', WorkflowCanvas, WORKFLOW_DEFAULTS, SCHEMAS.workflow, '#63d8c4'),
    shot('approval', 'S5 并行审批 · 全部通过才汇合', ApprovalConverge, APPROVAL_DEFAULTS, SCHEMAS.approval, '#df7d32'),
    shot('outro', 'S6 发布会合影 · 智慧供应链', OutroLaunch, OUTRO_DEFAULTS, SCHEMAS.outro, '#f7c43b'),
  ],
  transitions: [],
  captions: [],
  overlays: [],
  sfx: SFX_CUES.map((cue) => ({
    from: cue.from,
    duration: cue.durationInFrames,
    src: cue.src,
    volume: cue.volume,
    label: cue.note,
  })),
  bgm: [
    {
      from: 0,
      duration: TOTAL_FRAMES,
      src: BGM_TRACK.file,
      volume: BGM_TRACK.volume,
      label: 'Cat Walk · Arulo · Mixkit Stock Music Free License',
    },
  ],
  order: ['captions', 'overlays'] as const,
  original: SupplyChainPromoV2 as FC<Record<string, unknown>>,
};
