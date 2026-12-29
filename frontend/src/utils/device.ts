/** Mobile detection for choosing the independent mobile or desktop experience. */
export function preferMobile(): boolean {
  const ua = navigator.userAgent || ''
  if (/Android|iPhone|iPod|Mobile|HarmonyOS/i.test(ua)) return true
  // iPadOS reports as Mac with touch; narrow viewport also picks mobile.
  return window.matchMedia('(max-width: 820px)').matches
}
