<template>
  <component :is="mobile ? DialogRoot : PopoverRoot" v-model:open="open">
    <component :is="mobile ? DialogTrigger : PopoverTrigger" as-child>
      <button type="button" class="kxp-sku-trigger" :aria-label="triggerLabel">
        <span class="kxp-sku-label">{{ selected?.label || t('productDetail.skuTitle') }}</span>
        <span v-if="selected" class="kxp-sku-stock">{{ selected.stock }}</span>
        <ChevronDown :size="16" aria-hidden="true" />
      </button>
    </component>
    <component :is="mobile ? DialogPortal : PopoverPortal">
      <DialogOverlay v-if="mobile" class="kxp-sku-backdrop" />
      <component
        :is="mobile ? DialogContent : PopoverContent"
        :class="['kxp-sku-panel', mobile ? 'kxp-sku-sheet' : 'kxp-sku-popover']"
        v-bind="mobile ? { 'aria-describedby': undefined } : { align: 'start', sideOffset: 6, collisionPadding: 12, 'aria-label': t('productDetail.skuTitle') }"
        @open-auto-focus="focusPanel"
      >
        <div v-if="mobile" class="kxp-sku-heading">
          <DialogTitle>{{ t('productDetail.skuTitle') }}</DialogTitle>
          <button ref="closeButton" type="button" :aria-label="t('announcement.close')" @click="open = false">
            <X :size="19" />
          </button>
        </div>
        <label class="kxp-sku-search">
          <Search :size="16" aria-hidden="true" />
          <input ref="search" v-model="query" type="search" :aria-label="t('productDetail.skuSearch')" :placeholder="t('productDetail.skuSearch')" autocomplete="off" />
        </label>
        <div class="kxp-sku-list">
          <button v-for="option in filtered" :key="option.id" type="button" class="kxp-sku-row" :aria-pressed="option.id === modelValue" :disabled="option.disabled" @click="select(option)">
            <span class="kxp-sku-label">{{ option.label }}</span>
            <Check v-if="option.id === modelValue" :size="15" aria-hidden="true" />
            <span class="kxp-sku-stock">{{ option.stock }}</span>
          </button>
          <p v-if="filtered.length === 0" role="status" class="kxp-sku-empty">{{ t('productDetail.skuNoMatches') }}</p>
        </div>
      </component>
    </component>
  </component>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useMediaQuery } from '@vueuse/core'
import { Check, ChevronDown, Search, X } from 'lucide-vue-next'
import {
  DialogRoot, DialogTrigger, DialogPortal, DialogOverlay, DialogContent, DialogTitle,
  PopoverRoot, PopoverTrigger, PopoverPortal, PopoverContent,
} from 'reka-ui'

interface SkuOption {
  id: number
  label: string
  stock: string
  disabled: boolean
}

const props = defineProps<{ options: SkuOption[]; modelValue: number }>()
const emit = defineEmits<{ 'update:modelValue': [value: number] }>()
const { t } = useI18n()
const mobile = useMediaQuery('(max-width: 767px)')
const open = ref(false)
const query = ref('')
const search = ref<HTMLInputElement>()
const closeButton = ref<HTMLButtonElement>()
const selected = computed(() => props.options.find(option => option.id === props.modelValue))
const triggerLabel = computed(() => [t('productDetail.skuTitle'), selected.value?.label, selected.value?.stock].filter(Boolean).join(' · '))
const filtered = computed(() => {
  const keyword = query.value.trim().toLocaleLowerCase()
  return props.options.filter(option => option.label.toLocaleLowerCase().includes(keyword))
})

watch(mobile, () => { open.value = false })
watch(open, () => { query.value = '' }, { flush: 'sync' })

function focusPanel(event: Event) {
  event.preventDefault()
  if (mobile.value) closeButton.value?.focus()
  else search.value?.focus()
}

function select(option: SkuOption) {
  if (option.disabled) return
  emit('update:modelValue', option.id)
  open.value = false
}
</script>

<style>
.kxp-sku-trigger,.kxp-sku-panel {
  color: var(--color-foreground);
  background: var(--color-card);
  border: 1px solid var(--hairline-strong, var(--color-border));
  border-radius: 10px;
}

.kxp-sku-trigger,.kxp-sku-row {
  display: flex;
  align-items: center;
  gap: .55rem;
  width: 100%;
  min-width: 0;
  min-height: 44px;
  padding: .6rem .85rem;
  text-align: start;
  font-size: .9rem;
}

.kxp-sku-label {
  min-width: 0;
  overflow-wrap: anywhere;
  font-weight: 600;
}

.kxp-sku-stock {
  margin-inline-start: auto;
  flex-shrink: 0;
  font-size: .78rem;
  color: var(--color-muted-foreground);
}

.kxp-sku-trigger svg,.kxp-sku-row svg {
  flex-shrink: 0;
}

.kxp-sku-panel {
  display: flex;
  flex-direction: column;
  overflow: hidden;
  z-index: 101;
  box-shadow: 0 10px 32px #0002;
}

.kxp-sku-popover {
  width: var(--reka-popover-trigger-width);
  max-height: min(340px,var(--reka-popover-content-available-height));
}

.kxp-sku-backdrop {
  position: fixed;
  inset: 0;
  background: #0006;
  z-index: 100;
}

.kxp-sku-sheet {
  position: fixed;
  inset: auto 0 0;
  max-height: 76dvh;
  border-radius: 18px 18px 0 0;
  padding-bottom: env(safe-area-inset-bottom);
}

.kxp-sku-heading {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: .3rem .6rem 0 1rem;
  font-weight: 700;
}

.kxp-sku-heading button {
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
}

.kxp-sku-search {
  display: flex;
  align-items: center;
  flex: none;
  gap: .55rem;
  margin: .6rem;
  padding-inline: .7rem;
  border: 1px solid var(--color-border);
  border-radius: 7px;
  color: var(--color-muted-foreground);
}

.kxp-sku-search:focus-within {
  border-color: color-mix(in srgb,var(--color-muted-foreground) 55%,var(--color-border));
}

.kxp-sku-search input {
  width: 100%;
  min-width: 0;
  height: 40px;
  background: transparent;
  color: var(--color-foreground);
  font-size: 1rem;
  outline: none;
}

.kxp-sku-list {
  overflow-y: auto;
  overscroll-behavior: contain;
  min-height: 0;
  padding: 0 .3rem .3rem;
}

.kxp-sku-row {
  border-radius: 6px;
}

.kxp-sku-row[aria-pressed=true],.kxp-sku-row:hover:enabled {
  background: var(--color-muted);
}

.kxp-sku-row:disabled {
  opacity: .5;
}

.kxp-sku-empty {
  margin: 1rem;
  text-align: center;
  color: var(--color-muted-foreground);
}

.kxp-sku-panel .kxp-sku-search input:focus-visible {
  outline: none!important;
  box-shadow: none;
}

.kxp-sku-panel.kxp-sku-sheet {
  border-bottom-left-radius: 0;
  border-bottom-right-radius: 0;
}
</style>
