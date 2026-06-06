<template>
  <AppLayout>
    <div class="space-y-5">
      <div class="flex flex-col gap-3 md:flex-row md:items-end md:justify-between">
        <div>
          <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
            {{ t('leaderboard.title') }}
          </h1>
          <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
            {{ t('leaderboard.description') }}
          </p>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <div class="inline-flex rounded-lg border border-gray-200 bg-white p-1 dark:border-dark-700 dark:bg-dark-800">
            <button
              v-for="periodOption in periodOptions"
              :key="periodOption.value"
              type="button"
              :class="[
                'rounded-md px-3 py-1.5 text-sm font-medium transition-colors',
                period === periodOption.value
                  ? 'bg-primary-600 text-white'
                  : 'text-gray-600 hover:bg-gray-100 dark:text-dark-300 dark:hover:bg-dark-700'
              ]"
              @click="period = periodOption.value"
            >
              {{ periodOption.label }}
            </button>
          </div>

          <select v-model="sortBy" class="input h-9 w-40 py-1.5 text-sm">
            <option v-for="option in sortOptions" :key="option.value" :value="option.value">
              {{ option.label }}
            </option>
          </select>
        </div>
      </div>

      <div class="grid gap-3 md:grid-cols-4">
        <div class="rounded-lg border border-gray-200 bg-white p-4 dark:border-dark-700 dark:bg-dark-800">
          <p class="text-xs font-medium uppercase text-gray-500 dark:text-dark-400">
            {{ t('leaderboard.stats.users') }}
          </p>
          <p class="mt-2 text-2xl font-semibold text-gray-900 dark:text-white">
            {{ formatInteger(data?.total_users || 0) }}
          </p>
        </div>
        <div class="rounded-lg border border-gray-200 bg-white p-4 dark:border-dark-700 dark:bg-dark-800">
          <p class="text-xs font-medium uppercase text-gray-500 dark:text-dark-400">
            {{ t('leaderboard.stats.requests') }}
          </p>
          <p class="mt-2 text-2xl font-semibold text-gray-900 dark:text-white">
            {{ formatInteger(data?.total_requests || 0) }}
          </p>
        </div>
        <div class="rounded-lg border border-gray-200 bg-white p-4 dark:border-dark-700 dark:bg-dark-800">
          <p class="text-xs font-medium uppercase text-gray-500 dark:text-dark-400">
            {{ t('leaderboard.stats.tokens') }}
          </p>
          <p class="mt-2 text-2xl font-semibold text-gray-900 dark:text-white">
            {{ formatInteger(data?.total_tokens || 0) }}
          </p>
        </div>
        <div class="rounded-lg border border-gray-200 bg-white p-4 dark:border-dark-700 dark:bg-dark-800">
          <p class="text-xs font-medium uppercase text-gray-500 dark:text-dark-400">
            {{ t('leaderboard.stats.actualCost') }}
          </p>
          <p class="mt-2 text-2xl font-semibold text-gray-900 dark:text-white">
            {{ formatCurrency(data?.total_actual_cost || 0) }}
          </p>
        </div>
      </div>

      <div v-if="currentUserOutsideTop" class="rounded-lg border border-primary-200 bg-primary-50 p-4 dark:border-primary-900/50 dark:bg-primary-900/20">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div>
            <p class="text-sm font-semibold text-primary-800 dark:text-primary-200">
              {{ t('leaderboard.currentUser.title') }}
            </p>
            <p class="mt-1 text-sm text-primary-700 dark:text-primary-300">
              {{
                t('leaderboard.currentUser.rank', {
                  rank: data?.current_user?.rank,
                  value: metricValue(data?.current_user || null)
                })
              }}
            </p>
          </div>
          <span class="rounded-md bg-white px-3 py-1 text-sm font-semibold text-primary-700 dark:bg-dark-800 dark:text-primary-300">
            #{{ data?.current_user?.rank }}
          </span>
        </div>
      </div>

      <div class="overflow-hidden rounded-lg border border-gray-200 bg-white dark:border-dark-700 dark:bg-dark-800">
        <div class="flex items-center justify-between border-b border-gray-100 px-4 py-3 dark:border-dark-700">
          <div>
            <p class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('leaderboard.table.title') }}
            </p>
            <p class="text-xs text-gray-500 dark:text-dark-400">
              {{ rangeLabel }}
            </p>
          </div>
          <button
            type="button"
            class="rounded-md border border-gray-200 px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 dark:border-dark-600 dark:text-dark-200 dark:hover:bg-dark-700"
            :disabled="loading"
            @click="loadLeaderboard"
          >
            {{ t('common.refresh') }}
          </button>
        </div>

        <div v-if="loading" class="flex justify-center py-12">
          <div class="h-8 w-8 animate-spin rounded-full border-2 border-primary-500 border-t-transparent"></div>
        </div>
        <div v-else-if="error" class="px-4 py-10 text-center text-sm text-red-600 dark:text-red-400">
          {{ error }}
        </div>
        <div v-else-if="!data?.ranking.length" class="px-4 py-10 text-center text-sm text-gray-500 dark:text-dark-400">
          {{ t('leaderboard.empty') }}
        </div>
        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-100 dark:divide-dark-700">
            <thead class="bg-gray-50 dark:bg-dark-900/40">
              <tr>
                <th class="w-20 px-4 py-3 text-left text-xs font-semibold uppercase text-gray-500 dark:text-dark-400">
                  {{ t('leaderboard.table.rank') }}
                </th>
                <th class="px-4 py-3 text-left text-xs font-semibold uppercase text-gray-500 dark:text-dark-400">
                  {{ t('leaderboard.table.user') }}
                </th>
                <th class="px-4 py-3 text-right text-xs font-semibold uppercase text-gray-500 dark:text-dark-400">
                  {{ t('leaderboard.table.tokens') }}
                </th>
                <th class="px-4 py-3 text-right text-xs font-semibold uppercase text-gray-500 dark:text-dark-400">
                  {{ t('leaderboard.table.requests') }}
                </th>
                <th class="px-4 py-3 text-right text-xs font-semibold uppercase text-gray-500 dark:text-dark-400">
                  {{ t('leaderboard.table.actualCost') }}
                </th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100 dark:divide-dark-700">
              <tr
                v-for="item in data.ranking"
                :key="item.rank"
                :class="item.is_current_user ? 'bg-primary-50/80 dark:bg-primary-900/20' : ''"
              >
                <td class="px-4 py-3 text-sm font-semibold text-gray-900 dark:text-white">
                  #{{ item.rank }}
                </td>
                <td class="px-4 py-3">
                  <div class="flex items-center gap-2">
                    <span class="text-sm font-medium text-gray-900 dark:text-white">
                      {{ item.display_name }}
                    </span>
                    <span
                      v-if="item.is_current_user"
                      class="rounded-md bg-primary-100 px-2 py-0.5 text-[11px] font-semibold text-primary-700 dark:bg-primary-900/50 dark:text-primary-200"
                    >
                      {{ t('leaderboard.table.you') }}
                    </span>
                  </div>
                </td>
                <td class="px-4 py-3 text-right text-sm text-gray-700 dark:text-dark-200">
                  {{ formatInteger(item.tokens) }}
                </td>
                <td class="px-4 py-3 text-right text-sm text-gray-700 dark:text-dark-200">
                  {{ formatInteger(item.requests) }}
                </td>
                <td class="px-4 py-3 text-right text-sm text-gray-700 dark:text-dark-200">
                  {{ formatCurrency(item.actual_cost) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { getLeaderboard, type UserLeaderboardItem, type UserLeaderboardPeriod, type UserLeaderboardResponse, type UserLeaderboardSort } from '@/api/usage'

const { t } = useI18n()

const period = ref<UserLeaderboardPeriod>('today')
const sortBy = ref<UserLeaderboardSort>('tokens')
const loading = ref(false)
const error = ref('')
const data = ref<UserLeaderboardResponse | null>(null)

const periodOptions = computed(() => [
  { value: 'today' as const, label: t('leaderboard.period.today') },
  { value: 'week' as const, label: t('leaderboard.period.week') },
  { value: 'month' as const, label: t('leaderboard.period.month') },
])

const sortOptions = computed(() => [
  { value: 'tokens' as const, label: t('leaderboard.sort.tokens') },
  { value: 'actual_cost' as const, label: t('leaderboard.sort.actualCost') },
  { value: 'requests' as const, label: t('leaderboard.sort.requests') },
])

const rangeLabel = computed(() => {
  if (!data.value?.start_date || !data.value?.end_date) return ''
  return `${data.value.start_date} - ${data.value.end_date}`
})

const currentUserOutsideTop = computed(() => {
  const current = data.value?.current_user
  if (!current) return false
  return !data.value?.ranking.some((item) => item.is_current_user)
})

function formatInteger(value: number): string {
  return new Intl.NumberFormat().format(value || 0)
}

function formatCurrency(value: number): string {
  return `$${(value || 0).toFixed(4)}`
}

function metricValue(item: UserLeaderboardItem | null): string {
  if (!item) return '-'
  switch (sortBy.value) {
    case 'actual_cost':
    case 'cost':
      return formatCurrency(item.actual_cost)
    case 'requests':
      return formatInteger(item.requests)
    default:
      return formatInteger(item.tokens)
  }
}

async function loadLeaderboard(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    data.value = await getLeaderboard({
      period: period.value,
      sort_by: sortBy.value,
      limit: 10,
    })
  } catch (err) {
    console.error('Failed to load leaderboard:', err)
    error.value = t('leaderboard.failedToLoad')
  } finally {
    loading.value = false
  }
}

watch([period, sortBy], () => {
  loadLeaderboard()
})

onMounted(() => {
  loadLeaderboard()
})
</script>
