import React from 'react';
import { useCurrentFrame } from 'remotion';
import {
  BrandLockup,
  COLORS,
  EASE,
  FONT_CN,
  FONT_NUM,
  LightStage,
  TopMeta,
  alpha,
  clamp01,
  mixHex,
  ramp,
  softShadow,
} from '../theme';

const DEFAULT_MENU_DATA = [
  '系统管理|SYSTEM|用户管理,角色管理,菜单管理,部门管理,岗位管理,字典管理,参数设置,通知公告',
  '系统监控|MONITOR|在线用户,操作日志,登录日志,服务器监控,缓存管理,定时任务,任务日志',
  '系统工具|TOOL|代码生成',
  '流程管理|FLOWABLE|表单管理,流程定义,发起流程,我的待办,我的已办,我发起的,流程表达式,流程监听器',
].join('\n');

export const FUNCTIONS_DEFAULTS = {
  eyebrow: 'FUNCTION MAP · 功能全景',
  title: '4 大模块 · 24 个功能入口',
  subtitle: '从权限管理、系统监控，到代码生成与流程管理，全部一步直达。',
  menuData: DEFAULT_MENU_DATA,
  selectedItem: '流程定义',
  accent: COLORS.teal,
};

export type FunctionsMapProps = typeof FUNCTIONS_DEFAULTS;

type MenuGroup = {
  name: string;
  en: string;
  items: string[];
  color: string;
};

const GROUP_COLORS = ['#168372', '#23818c', '#c78927', '#df7e32'];

const parseMenu = (raw: string): MenuGroup[] => {
  const groups = raw
    .split(/\r?\n/)
    .map((line) => line.trim())
    .filter(Boolean)
    .map((line, i) => {
      const [name = '', en = '', items = ''] = line.split('|');
      return {
        name: name.trim(),
        en: en.trim(),
        items: items
          .split(/[,，]/)
          .map((item) => item.trim())
          .filter(Boolean),
        color: GROUP_COLORS[i % GROUP_COLORS.length],
      };
    })
    .filter((group) => group.name && group.items.length > 0);
  return groups.length === 4 ? groups : parseMenu(DEFAULT_MENU_DATA);
};

const TitleWithNumbers: React.FC<{ text: string; accent: string }> = ({ text, accent }) => {
  const parts = text.split(/(\d+)/g);
  return (
    <>
      {parts.map((part, i) =>
        /^\d+$/.test(part) ? (
          <span key={i} style={{ color: accent }}>
            {part}
          </span>
        ) : (
          <span key={i}>{part}</span>
        ),
      )}
    </>
  );
};

export const FunctionsMap: React.FC<Partial<FunctionsMapProps>> = ({
  eyebrow = FUNCTIONS_DEFAULTS.eyebrow,
  title = FUNCTIONS_DEFAULTS.title,
  subtitle = FUNCTIONS_DEFAULTS.subtitle,
  menuData = FUNCTIONS_DEFAULTS.menuData,
  selectedItem = FUNCTIONS_DEFAULTS.selectedItem,
  accent = FUNCTIONS_DEFAULTS.accent,
}) => {
  const frame = useCurrentFrame();
  const groups = parseMenu(menuData);

  const headerIn = ramp(frame, 0, 18, EASE.outStrong);
  const eyebrowIn = ramp(frame, 4, 16, EASE.out);
  const subIn = ramp(frame, 20, 18, EASE.out);

  // list-reveal: global drift and per-column search-for-place are decoupled layers.
  const drift = 18 - 36 * ramp(frame, 8, 158, EASE.linear);
  const selection = ramp(frame, 166, 12, EASE.outStrong);

  const emphasisOf = (index: number) => {
    if (index < 3) {
      const own = ramp(frame, 104 + index * 14, 8, EASE.out);
      const next = ramp(frame, 112 + index * 14, 10, EASE.out);
      return clamp01(own - next);
    }
    return ramp(frame, 146, 10, EASE.outStrong);
  };

  let serial = 1;
  return (
    <LightStage glowAt={{ x: 85, y: 12 }} warmAt={{ x: 9, y: 90 }}>
      <div style={{ opacity: headerIn }}>
        <BrandLockup tone="light" />
        <TopMeta tone="light">FUNCTION MAP · 4 × 24</TopMeta>
      </div>

      <div style={{ position: 'absolute', left: 96, top: 158, width: 1600 }}>
        <div
          style={{
            fontFamily: FONT_NUM,
            fontSize: 25,
            lineHeight: 1,
            fontWeight: 650,
            letterSpacing: '0.2em',
            color: accent,
            opacity: eyebrowIn,
            transform: `translateY(${((1 - eyebrowIn) * 14).toFixed(2)}px)`,
          }}
        >
          {eyebrow}
        </div>
        <div
          style={{
            marginTop: 16,
            fontFamily: FONT_CN,
            fontSize: 72,
            lineHeight: 1.12,
            fontWeight: 860,
            letterSpacing: '-0.045em',
            color: COLORS.ink,
            opacity: headerIn,
            transform: `translateY(${((1 - headerIn) * 22).toFixed(2)}px)`,
            whiteSpace: 'nowrap',
          }}
        >
          <TitleWithNumbers text={title} accent={accent} />
        </div>
        <div
          style={{
            marginTop: 14,
            fontFamily: FONT_CN,
            fontSize: 32,
            lineHeight: 1.35,
            fontWeight: 500,
            color: COLORS.muted,
            opacity: subIn,
            transform: `translateY(${((1 - subIn) * 12).toFixed(2)}px)`,
            whiteSpace: 'nowrap',
          }}
        >
          {subtitle}
        </div>
      </div>

      <div
        style={{
          position: 'absolute',
          left: 96,
          right: 96,
          top: 390,
          display: 'grid',
          gridTemplateColumns: 'repeat(4, 1fr)',
          gap: 22,
          pointerEvents: 'none',
        }}
      >
        {groups.map((group, gi) => {
          const groupStart = 10 + gi * 14;
          const gLin = clamp01((frame - groupStart) / 26);
          const gP = EASE.softBack(gLin);
          const gOut = EASE.out(gLin);
          const groupBlur = (1 - gOut) * 7;
          const emphasis = emphasisOf(gi);
          const isSelectedGroup = selection > 0 && gi === 3;
          const borderStrength = Math.max(emphasis, isSelectedGroup ? selection : 0);
          const borderColor = mixHex('#d5e7e2', group.color, borderStrength);

          return (
            <div
              key={group.name}
              style={{
                position: 'relative',
                height: 590,
                boxSizing: 'border-box',
                padding: '26px 24px 20px',
                borderRadius: 24,
                overflow: 'hidden',
                background: 'rgba(255,255,255,0.94)',
                border: isSelectedGroup && selection > 0.25 ? `2.5px solid ${group.color}` : `1.5px solid ${borderColor}`,
                boxShadow: `${
                  isSelectedGroup && selection > 0.1
                    ? `0 24px 54px rgba(19,122,106,${(0.15 + 0.05 * selection).toFixed(3)}), 0 0 0 5px rgba(33,163,141,${(0.08 * selection).toFixed(3)})`
                    : softShadow(16, 0.1)
                }`,
                opacity: Math.min(1, gLin * 2.25),
                filter: groupBlur > 0.25 ? `blur(${groupBlur.toFixed(2)}px)` : undefined,
                transform: `translateY(${(drift + (1 - gP) * 42 - 6 * emphasis).toFixed(
                  2,
                )}px) scale(${(0.84 + 0.16 * gP + 0.006 * emphasis).toFixed(4)})`,
                transformOrigin: '50% 40%',
                fontFamily: FONT_CN,
              }}
            >
              <div
                style={{
                  position: 'absolute',
                  left: 0,
                  right: 0,
                  top: 0,
                  height: 8,
                  background: group.color,
                  boxShadow: borderStrength > 0.1 ? `0 0 18px ${alpha(group.color, 0.45 * borderStrength)}` : undefined,
                }}
              />
              <div
                style={{
                  height: 62,
                  boxSizing: 'border-box',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  borderBottom: '1.5px solid #dbeae6',
                  paddingBottom: 12,
                }}
              >
                <div
                  style={{
                    fontSize: 36,
                    lineHeight: 1,
                    fontWeight: 830,
                    letterSpacing: '-0.025em',
                    color: COLORS.ink,
                    whiteSpace: 'nowrap',
                  }}
                >
                  {group.name}
                </div>
                <div
                  style={{
                    fontFamily: FONT_NUM,
                    fontSize: 32,
                    lineHeight: 1,
                    fontWeight: 760,
                    color: group.color,
                  }}
                >
                  {group.items.length}
                </div>
              </div>

              <div style={{ marginTop: 16, display: 'flex', flexDirection: 'column', gap: 4 }}>
                {group.items.map((item, ii) => {
                  const rowStart = groupStart + 8 + ii * 3;
                  const lin = clamp01((frame - rowStart) / 13);
                  const p = EASE.softBack(lin);
                  const blur = (1 - EASE.out(lin)) * 5;
                  const hot = item === selectedItem && gi === 3;
                  const rowSelection = hot ? selection : 0;
                  const number = String(serial++).padStart(2, '0');
                  return (
                    <div
                      key={item}
                      style={{
                        height: 52,
                        boxSizing: 'border-box',
                        padding: '0 14px',
                        borderRadius: 13,
                        display: 'flex',
                        alignItems: 'center',
                        gap: 14,
                        opacity: Math.min(1, lin * 2.25),
                        filter: blur > 0.25 ? `blur(${blur.toFixed(2)}px)` : undefined,
                        transform: `translateY(${((1 - p) * 18).toFixed(
                          2,
                        )}px) scale(${(0.86 + 0.14 * p).toFixed(4)})`,
                        transformOrigin: '28% 50%',
                        background:
                          rowSelection > 0
                            ? `linear-gradient(90deg, rgba(218,244,237,${rowSelection.toFixed(
                                3,
                              )}), rgba(231,248,243,${rowSelection.toFixed(3)}))`
                            : 'transparent',
                        boxShadow:
                          rowSelection > 0.05
                            ? `inset 0 0 0 2px ${alpha('#2bb39c', rowSelection)}`
                            : undefined,
                        color: rowSelection > 0.5 ? '#0d6c61' : COLORS.ink,
                      }}
                    >
                      <span
                        style={{
                          width: 34,
                          flex: '0 0 34px',
                          fontFamily: FONT_NUM,
                          fontSize: 25,
                          lineHeight: 1,
                          fontWeight: 650,
                          color: rowSelection > 0.5 ? accent : '#8ca9a4',
                        }}
                      >
                        {number}
                      </span>
                      <span
                        style={{
                          fontSize: 40,
                          lineHeight: 1,
                          fontWeight: rowSelection > 0.5 ? 820 : 680,
                          letterSpacing: '-0.02em',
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
    </LightStage>
  );
};

FunctionsMap.displayName = 'FunctionsMap';
