<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink } from 'vue-router'
import Card from '@/components/ui/Card.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import api from '@/lib/api'
import { discountInputError, formatDiscount, tgInputError } from '@/lib/discount'


const form = ref({
  name: '',
  contact_name: '',
  contact_phone: '',
  commission_mode: 'agent',
  remark: '',
  tg_account: '',
  discount_percent: '',
})
const loading = ref(false)
const err = ref('')
const ok = ref('')

const discountPreview = computed(() => {
  const text = form.value.discount_percent.trim()
  if (!text || discountInputError(text)) return ''
  return formatDiscount(text.replace(/%$/, '').trim())
})

async function submit() {
  err.value = ''
  ok.value = ''
  const name = form.value.name.trim()
  const contact = form.value.contact_name.trim()
  const phone = form.value.contact_phone.trim()
  if (!name || !contact || !phone) {
    err.value = '请填写供货商名称、联系人和电话'
    return
  }
  const tgErr = tgInputError(form.value.tg_account)
  if (tgErr) {
    err.value = tgErr
    return
  }
  const dErr = discountInputError(form.value.discount_percent)
  if (dErr) {
    err.value = dErr
    return
  }
  loading.value = true
  try {
    const { data } = await api.post('/merchant-applications', {
      name,
      contact_name: contact,
      contact_phone: phone,
      commission_mode: form.value.commission_mode,
      remark: form.value.remark.trim(),
      tg_account: form.value.tg_account.trim(),
      discount_percent: form.value.discount_percent.trim().replace(/%$/, '').trim(),
    })
    if (data.code !== 0) throw new Error(data.message || '提交失败')
    ok.value = '申请已提交，请等待管理员审核。'
    form.value = { name: '', contact_name: '', contact_phone: '', commission_mode: 'agent', remark: '', tg_account: '', discount_percent: '' }
  } catch (e: any) {
    err.value = e?.response?.data?.message || e.message || '提交失败'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="relative flex min-h-full items-center justify-center overflow-hidden px-4 py-10">
    <div class="pointer-events-none absolute inset-0" aria-hidden="true">
      <div class="pagoda-glow absolute left-1/2 top-[18%] h-[420px] w-[720px] -translate-x-1/2 rounded-full opacity-70"></div>
    </div>
    <Card class="relative z-[1] w-full max-w-lg anim-fade-up" :layer="2">
      <div class="mb-1 text-[11px] tracking-[0.16em] text-muted">玲珑 · 供货商入驻</div>
      <h1 class="mb-1 text-2xl font-semibold tracking-[0.12em] text-[#1e2d32]">申请成为供货商</h1>
      <p class="mb-6 text-sm leading-relaxed text-muted">
        提交后由平台管理员审核。通过后即可入驻；供货商无等级、不参与分佣。默认统一加价 30%，也可由管理员单独调整。
      </p>

      <div class="space-y-3.5">
        <div class="field-row">
          <label class="field-label" for="apply-name">供货商名称</label>
          <div class="min-w-0 flex-1">
            <Input id="apply-name" v-model="form.name" placeholder="请输入供货商名称" />
          </div>
        </div>
        <div class="field-row">
          <label class="field-label" for="apply-contact">联系人</label>
          <div class="min-w-0 flex-1">
            <Input id="apply-contact" v-model="form.contact_name" placeholder="请输入联系人姓名" />
          </div>
        </div>
        <div class="field-row">
          <label class="field-label" for="apply-phone">联系电话</label>
          <div class="min-w-0 flex-1">
            <Input id="apply-phone" v-model="form.contact_phone" placeholder="请输入联系电话" />
          </div>
        </div>
        <div class="field-row">
          <label class="field-label" for="apply-tg">TG 号</label>
          <div class="min-w-0 flex-1">
            <Input id="apply-tg" v-model="form.tg_account" placeholder="Telegram 账号，如 @your_tg" />
          </div>
        </div>
        <div class="field-row field-row-top">
          <label class="field-label" for="apply-discount">优惠比例</label>
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2">
              <div class="relative min-w-0 flex-1">
                <Input id="apply-discount" v-model="form.discount_percent" placeholder="0–100，如 50" class="pr-9" />
                <span class="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-sm text-muted">%</span>
              </div>
              <Transition name="discount-chip">
                <span
                  v-if="discountPreview"
                  class="inline-flex h-9 shrink-0 items-center rounded-full border border-[rgba(63,122,92,0.24)] bg-[rgba(63,122,92,0.08)] px-3 text-sm font-medium tracking-wide text-[#3f7a5c]"
                  data-testid="discount-preview"
                >{{ discountPreview }}</span>
              </Transition>
            </div>
            <p class="mt-1.5 pl-1 text-xs text-muted">填写您能提供的优惠比例，例如填 50 将显示为「优惠50%」</p>
          </div>
        </div>
        <div class="field-row">
          <label class="field-label" for="apply-remark">备注</label>
          <div class="min-w-0 flex-1">
            <Input id="apply-remark" v-model="form.remark" placeholder="可选" />
          </div>
        </div>
        <p v-if="err" class="text-sm text-[#b45a4e]">{{ err }}</p>
        <p v-if="ok" class="text-sm text-[#3f7a5c]">{{ ok }}</p>
        <Button class="w-full" :disabled="loading" @click="submit">{{ loading ? '提交中…' : '提交入驻申请' }}</Button>
        <div class="pt-1 text-center text-xs text-muted">
          已有账号？
          <RouterLink class="text-primary underline-offset-2 hover:underline" to="/login">返回登录</RouterLink>
        </div>
      </div>
    </Card>
  </div>
</template>

<style scoped>
.field-row {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}
.field-row-top {
  align-items: flex-start;
}
.field-label {
  width: 5.5rem;
  flex-shrink: 0;
  text-align: right;
  font-size: 0.875rem;
  font-weight: 500;
  letter-spacing: 0.04em;
  color: #3d5c60;
  white-space: nowrap;
}
.field-row-top .field-label {
  line-height: 2.75rem;
}
@media (max-width: 480px) {
  .field-row {
    flex-direction: column;
    align-items: stretch;
    gap: 0.35rem;
  }
  .field-label {
    width: auto;
    text-align: left;
    padding-left: 0.25rem;
  }
  .field-row-top .field-label {
    line-height: 1.5;
  }
}
.discount-chip-enter-active,
.discount-chip-leave-active {
  transition: opacity 0.28s ease, transform 0.28s cubic-bezier(0.22, 1, 0.36, 1);
}
.discount-chip-enter-from,
.discount-chip-leave-to {
  opacity: 0;
  transform: translateY(4px) scale(0.96);
}
</style>
