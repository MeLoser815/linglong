// 供货商自填优惠比例的展示：50 -> 「优惠50%」
export function formatDiscount(v: string | number | null | undefined): string {
  if (v === null || v === undefined || v === '') return '—'
  const n = Number(v)
  if (!Number.isFinite(n)) return '—'
  const s = n.toFixed(2).replace(/\.?0+$/, '')
  return '优惠' + s + '%'
}

// 输入校验：0~100，最多两位小数；返回错误文案或空串
export function discountInputError(text: string): string {
  const s = text.trim().replace(/%$/, '').trim()
  if (!s) return '请填写优惠比例'
  if (!/^\d{1,3}(\.\d{1,2})?$/.test(s)) return '优惠比例需为 0 到 100 的数字，如 50'
  const n = Number(s)
  if (n < 0 || n > 100) return '优惠比例需在 0 到 100 之间'
  return ''
}

export function tgInputError(text: string): string {
  const s = text.trim().replace(/^@/, '').trim()
  if (!s) return '请填写 TG 号'
  if (!/^[A-Za-z0-9_]{5,32}$/.test(s)) return 'TG 号格式不正确（5–32 位字母、数字或下划线，可带 @）'
  return ''
}
