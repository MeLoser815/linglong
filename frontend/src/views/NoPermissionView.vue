<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ShieldOff } from '@lucide/vue'
import Card from '@/components/ui/Card.vue'
import Button from '@/components/ui/Button.vue'
import { useAuthStore } from '@/stores/auth'
import { homePathFor } from '@/lib/menus'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const denied = computed(() => route.query.denied === '1')
const home = computed(() => homePathFor(auth.user))
</script>

<template>
  <div class="flex min-h-[60vh] items-center justify-center">
    <Card class="anim-fade-up w-full max-w-md text-center">
      <div class="mx-auto mb-4 flex h-14 w-14 items-center justify-center rounded-2xl border border-[rgba(184,160,106,0.28)] bg-[rgba(184,160,106,0.09)]">
        <ShieldOff class="h-7 w-7 text-[#8a7340]" :stroke-width="1.6" />
      </div>
      <div class="section-title text-lg">没有权限</div>
      <p class="mt-2 text-sm leading-6 text-muted">
        <template v-if="denied">您的账号没有被分配访问该页面的权限。</template>
        <template v-else>您的账号目前没有被分配任何可见菜单。</template>
        如需开通，请联系管理员在「权限分配」中设置。
      </p>
      <div class="mt-5 flex justify-center gap-2">
        <Button v-if="home !== '/no-permission'" size="sm" @click="router.replace(home)">返回可用页面</Button>
      </div>
    </Card>
  </div>
</template>
