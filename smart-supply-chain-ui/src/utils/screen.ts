import { onBeforeUnmount, ref } from 'vue'

// 侧栏和列表共用窄屏断点，切换横竖屏时同步更新
export function useCompactLayout() {
  const screen = window.matchMedia('(max-width: 720px)')
  const compact = ref(screen.matches)
  function update(event: MediaQueryListEvent) {
    compact.value = event.matches
  }
  screen.addEventListener('change', update)
  onBeforeUnmount(() => screen.removeEventListener('change', update))
  return compact
}
