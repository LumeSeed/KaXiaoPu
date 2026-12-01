<template>
  <span class="store-price">
    <span class="store-price-amount">{{ displayAmount }}</span>
    <span v-if="displayAmount !== '-'" class="store-price-currency">{{ ' ' + currencyCode }}</span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useLocalized } from '../composables/useProduct'

const props = defineProps<{ amount: string | number | null | undefined; currency?: string }>()
const { formatPrice, siteCurrency } = useLocalized()
const displayAmount = computed(() => formatPrice(props.amount, ''))
const currencyCode = computed(() => props.currency?.trim().toUpperCase() || siteCurrency.value)
</script>
