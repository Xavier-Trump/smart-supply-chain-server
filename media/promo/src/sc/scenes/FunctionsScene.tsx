import React from 'react';
import { Easing, useCurrentFrame } from 'remotion';
import {
  C,
  FONT_CN,
  FONT_NUM,
  LightBackdrop,
  alpha,
  easeOut,
  easeSoftBack,
  mixHex,
  ramp,
} from '../theme';

const DEFAULT_MENU_DATA = [
  '系统管理|SYSTEM|用户管理,角色管理,菜单管理,部门管理,岗位管理,字典管理,参数设置,通知公告',
  '系统监控|MONITOR|在线用户,操作日志,登录日志,服务器监控,缓存管理,定时任务,任务日志',
  '系统工具|TOOL|代码生成',
  '流程管理|FLOWABLE|表单管理,流程定义,发起流程,我的待办,我的已办,我发起的,流程表达式,流程监听器',
].join('\n');

export const FUNCTIONS_SCENE_DEFAULTS = {
  eyebrow: 'FUNCTION MAP · 功能全景',
  title: '4 大模块 · 24 个功能入口',
  summaryValue: '4 × 24',
  summaryNote: '左侧菜单完整展开，所见即可达',
  menuData: DEFAULT_MENU_DATA,
  selectedItem: '流程定义',
  accent: C.teal,
};

export type FunctionsSceneProps = typeof FUNCTIONS_SCENE_DEFAULTS;

type MenuGroup = {
  name: string;
  en: string;
  items: string[];
};

const parseMenuData = (raw: string): MenuGroup[] => {
  const parsed = raw
    .split(/\r?\n/)
    .map((line) => line.trim())
    .filter(Boolean)
    .map((line) => {
      const [name = '', en = '', itemText = ''] = line.split('|');
      return {
        name: name.trim(),
        en: en.trim(),
        items: itemText
          .split(/[,，]/)
          .map((s) => s.trim())
          .filter(Boolean),
      };
    })
    .filter((g) => g.name && g.items.length > 0);

  if (parsed.length !== 4 || parsed.some((g) => g.items.length === 0)) {
    return DEFAULT_MENU_DATA.split('\n').map((line) => {
      const [name, en, itemText] = line.split('|');
      return { name, en, items: itemText.split(',') };
    });
  }
  return parsed;
};

const GroupIcon: React.FC<{ kind: number }> = ({ kind }) => {
  const p = {
    fill: 'none',
    stroke: '#ffffff',
    strokeWidth: 2,
    strokeLinecap: 'round' as const,
    strokeLinejoin: 'round' as const,
  };
  return (
    <svg width={29} height={29} viewBox="0 0 24 24" aria-hidden>
      {kind === 0 ? (
        <>
          <path d="M4 6h16M4 12h16M4 18h16" {...p} />
          <circle cx={8} cy={6} r={2.2} {...p} fill="#163536" />
          <circle cx={16} cy={12} r={2.2} {...p} fill="#163536" />
          <circle cx={10} cy={18} r={2.2} {...p} fill="#163536" />
        </>
      ) : null}
      {kind === 1 ? (
        <>
          <circle cx={12} cy={12} r={8.2} {...p} />
          <path d="M6.5 12h2.3l1.5-3.2 2.1 6.4 1.6-3.2h3.5" {...p} />
        </>
      ) : null}
      {kind === 2 ? (
        <>
          <path d="M8.2 5.5C5.8 5.5 6.2 10.4 4 12c2.2 1.6 1.8 6.5 4.2 6.5" {...p} />
          <path d="M15.8 5.5c2.4 0 2 4.9 4.2 6.5-2.2 1.6-1.8 6.5-4.2 6.5" {...p} />
          <path d="M10.2 9.4l3.6 5.2M13.8 9.4l-3.6 5.2" {...p} />
        </>
      ) : null}
      {kind === 3 ? (
        <>
          <rect x={3.5} y={5} width={6.2} height={5.2} rx={1.4} {...p} />
          <rect x={14.3} y={13.8} width={6.2} height={5.2} rx={1.4} {...p} />
          <rect x={3.5} y={13.8} width={6.2} height={5.2} rx={1.4} {...p} />
          <path d="M9.7 8h2.2c2 0 3.1 1.1 3.1 3v2.8M9.7 16.4h4.6" {...p} />
        </>
      ) : null}
    </svg>
  );
};

const renderTitle = (text: string, accent: string) =>
  text.split(/(\d+)/g).map((token, i) =>
    /^\d+$/.test(token) ? (
      <span key={i} style={{ color: accent }}>
        {token}
      </span>
    ) : (
      <React.Fragment key={i}>{token}</React.Fragment>
    ),
  );

const COLUMN_REVEAL_START = [3, 13, 23, 30];
const GROUP_EMPHASIS_START = [100, 139, 172, 195];

export const FunctionsScene: React.FC<Partial<FunctionsSceneProps>> = ({
  eyebrow = FUNCTIONS_SCENE_DEFAULTS.eyebrow,
  title = FUNCTIONS_SCENE_DEFAULTS.title,
  summaryValue = FUNCTIONS_SCENE_DEFAULTS.summaryValue,
  summaryNote = FUNCTIONS_SCENE_DEFAULTS.summaryNote,
  menuData = FUNCTIONS_SCENE_DEFAULTS.menuData,
  selectedItem = FUNCTIONS_SCENE_DEFAULTS.selectedItem,
  accent = FUNCTIONS_SCENE_DEFAULTS.accent,
}) => {
  const frame = useCurrentFrame();
  const groups = parseMenuData(menuData);

  const headerIn = ramp(frame, 0, 18, easeOut);
  const headerBlur = (1 - headerIn) * 7;
  const summaryIn = ramp(frame, 7, 19, easeOut);
  // list-reveal 的核心 96px 匀速漂移：+48 → −48，216f 后停住给尾段静止阅读窗口。
  const drift = 48 - 96 * ramp(frame, 0, 216, Easing.linear);

  const emphasisWeight = (index: number) => {
    const own = ramp(frame, GROUP_EMPHASIS_START[index], 8, easeOut);
    const next =
      index < GROUP_EMPHASIS_START.length - 1
        ? ramp(frame, GROUP_EMPHASIS_START[index + 1], 8, easeOut)
        : 0;
    return Math.max(0, Math.min(1, own - next));
  };
  const selectedMix = ramp(frame, 266, 12, easeOut);

  return (
    <LightBackdrop>
      {/* 页眉 */}
      <div
        style={{
          position: 'absolute',
          left: 92,
          right: 92,
          top: 48,
          display: 'flex',
          alignItems: 'flex-end',
          justifyContent: 'space-between',
          opacity: headerIn,
          transform: `translateY(${((1 - headerIn) * 18).toFixed(2)}px)`,
          filter: headerBlur > 0.05 ? `blur(${headerBlur.toFixed(2)}px)` : undefined,
          fontFamily: FONT_CN,
        }}
      >
        <div>
          <div
            style={{
              color: accent,
              fontSize: 32,
              lineHeight: 1.2,
              fontWeight: 800,
              letterSpacing: '0.12em',
              whiteSpace: 'nowrap',
            }}
          >
            {eyebrow}
          </div>
          <div
            style={{
              marginTop: 8,
              color: C.ink,
              fontSize: 76,
              lineHeight: 1.08,
              fontWeight: 850,
              letterSpacing: '-0.045em',
              whiteSpace: 'nowrap',
            }}
          >
            {renderTitle(title, accent)}
          </div>
        </div>

        <div
          style={{
            textAlign: 'right',
            marginBottom: 4,
            opacity: summaryIn,
            transform: `translateY(${((1 - summaryIn) * 12).toFixed(2)}px)`,
          }}
        >
          <div
            style={{
              color: accent,
              fontFamily: FONT_NUM,
              fontSize: 68,
              lineHeight: 1,
              fontWeight: 760,
              letterSpacing: '-0.025em',
              whiteSpace: 'nowrap',
            }}
          >
            {summaryValue}
          </div>
          <div
            style={{
              marginTop: 9,
              color: C.muted,
              fontSize: 32,
              lineHeight: 1.2,
              letterSpacing: '0.04em',
              whiteSpace: 'nowrap',
            }}
          >
            {summaryNote}
          </div>
        </div>
      </div>

      {/* 四列菜单：每列均为单列纵向列表，第四列不再拆成两列 */}
      <div
        style={{
          position: 'absolute',
          left: 92,
          right: 92,
          top: 236,
          display: 'grid',
          gridTemplateColumns: '1fr 1fr 0.8fr 1fr',
          gap: 24,
          transform: `translateY(${drift.toFixed(3)}px)`,
          fontFamily: FONT_CN,
        }}
      >
        {groups.map((group, groupIndex) => {
          const colStart = COLUMN_REVEAL_START[groupIndex] ?? 3;
          const colIn = ramp(frame, Math.max(0, colStart - 3), 16, easeOut);
          const weight = emphasisWeight(groupIndex);
          const offset = groups
            .slice(0, groupIndex)
            .reduce((sum, g) => sum + g.items.length, 0);
          const borderColor = mixHex('#d5e4df', accent, weight);

          return (
            <div
              key={`${group.name}-${groupIndex}`}
              style={{
                height: 716,
                borderRadius: 28,
                overflow: 'hidden',
                background: C.white,
                border: `1.5px solid ${borderColor}`,
                boxShadow: `0 20px 55px rgba(23,75,67,0.11), 0 24px 64px ${alpha(accent, 0.19 * weight)}`,
                opacity: colIn,
                transform: `translateY(${((1 - colIn) * 18 - 4 * weight).toFixed(2)}px) scale(${(1 + 0.006 * weight).toFixed(4)})`,
                transformOrigin: '50% 20%',
                position: 'relative',
              }}
            >
              <div
                style={{
                  height: 102,
                  padding: '0 28px',
                  boxSizing: 'border-box',
                  display: 'flex',
                  alignItems: 'center',
                  background: C.sidebar,
                  color: C.white,
                  position: 'relative',
                  overflow: 'hidden',
                }}
              >
                <div
                  style={{
                    position: 'absolute',
                    inset: 0,
                    background: `linear-gradient(135deg, ${accent}, #0f5c54)`,
                    opacity: weight,
                  }}
                />
                <div
                  style={{
                    position: 'relative',
                    width: 52,
                    height: 52,
                    flex: '0 0 52px',
                    borderRadius: 15,
                    marginRight: 18,
                    background: 'rgba(255,255,255,0.12)',
                    display: 'grid',
                    placeItems: 'center',
                  }}
                >
                  <GroupIcon kind={groupIndex} />
                </div>
                <div style={{ position: 'relative', minWidth: 0 }}>
                  <div
                    style={{
                    fontSize: 38,
                      lineHeight: 1,
                      fontWeight: 850,
                      whiteSpace: 'nowrap',
                    }}
                  >
                    {group.name}
                  </div>
                </div>
                <div
                  style={{
                    position: 'relative',
                    marginLeft: 'auto',
                    minWidth: 56,
                    height: 48,
                    padding: '0 9px',
                    boxSizing: 'border-box',
                    borderRadius: 16,
                    background: C.gold,
                    color: '#183b36',
                    display: 'grid',
                    placeItems: 'center',
                    fontFamily: FONT_NUM,
                    fontSize: 32,
                    lineHeight: 1,
                    fontWeight: 800,
                  }}
                >
                  {group.items.length}
                </div>
              </div>

              <div
                style={{
                  padding: '16px 16px',
                  display: 'grid',
                  gap: 5,
                }}
              >
                {group.items.map((item, itemIndex) => {
                  const t0 = colStart + itemIndex * 4;
                  const linear = ramp(frame, t0, 24, Easing.linear);
                  const positioned = easeSoftBack(linear);
                  const unfocus = easeOut(linear);
                  const itemOpacity = Math.min(1, linear * 2.2);
                  const itemBlur = (1 - unfocus) * 8;
                  const isTarget =
                    groupIndex === groups.length - 1 && item === selectedItem;
                  const chosen = isTarget ? selectedMix : 0;
                  const numOpacity = ramp(frame, t0 + 2, 18, easeOut);
                  const number = String(offset + itemIndex + 1).padStart(2, '0');

                  return (
                    <div
                      key={`${item}-${itemIndex}`}
                      style={{
                        height: 68,
                        boxSizing: 'border-box',
                        borderRadius: 15,
                        display: 'flex',
                        alignItems: 'center',
                        padding: '0 16px',
                        background: mixHex('#f7faf9', '#e5f5f1', chosen),
                        border: `1px solid ${mixHex('#e0ece8', '#52ad9d', chosen)}`,
                        opacity: itemOpacity,
                        filter: itemBlur > 0.05 ? `blur(${itemBlur.toFixed(2)}px)` : undefined,
                        transform: `translateY(${((1 - positioned) * 44).toFixed(2)}px) scale(${(0.82 + 0.18 * positioned).toFixed(4)})`,
                        transformOrigin: '30% 50%',
                        boxShadow:
                          chosen > 0.01
                            ? `inset 0 0 0 1px ${alpha('#52ad9d', 0.12 * chosen)}`
                            : undefined,
                      }}
                    >
                      <span
                        style={{
                          width: 44,
                          flex: '0 0 44px',
                          color: mixHex('#83a09b', accent, chosen * 0.75),
                          fontFamily: FONT_NUM,
                          fontSize: 32,
                          lineHeight: 1,
                          fontWeight: 700,
                          opacity: numOpacity,
                        }}
                      >
                        {number}
                      </span>
                      <span
                        style={{
                          color: mixHex('#24443f', '#0e6c61', chosen),
                          fontSize: 44,
                          lineHeight: 1,
                          fontWeight: chosen > 0.5 ? 760 : 650,
                          letterSpacing: '-0.015em',
                          whiteSpace: 'nowrap',
                        }}
                      >
                        {item}
                      </span>
                    </div>
                  );
                })}
              </div>
            </div>
          );
        })}
      </div>
    </LightBackdrop>
  );
};

FunctionsScene.displayName = 'FunctionsScene';
