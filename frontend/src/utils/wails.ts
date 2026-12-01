export function windowMinimise() {
  ;(window as any).runtime?.WindowMinimise?.()
}

export function windowToggleMaximise() {
  ;(window as any).runtime?.WindowToggleMaximise?.()
}

export function windowClose() {
  ;(window as any).runtime?.Quit?.()
}

export async function windowIsMaximised(): Promise<boolean> {
  const fn = (window as any).runtime?.WindowIsMaximised
  if (typeof fn === 'function') {
    return await fn()
  }
  return false
}
