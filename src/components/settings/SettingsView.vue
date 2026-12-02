<script setup lang="ts">
import { computed } from 'vue';
import { useStore } from 'vuex';
import type { WatchlistItems } from '@/services/WatchItemFactory';
import { WatchlistType } from '@/core/models/BaseModel';
import PieChart from '@/components/common/charts/PieChart.vue';
import BarChart from '@/components/common/charts/BarChart.vue';
import type { ChartInfo, ChartData } from '@/components/common/charts/ChartsUtil';

const store = useStore();
const items = computed<WatchlistItems[]>(() => store.state.items);
const types = [WatchlistType.Movie, WatchlistType.Series, WatchlistType.Documentary, WatchlistType.Game];
const itemsInfo = computed<ChartInfo>(() => ({
  title: 'Watchlist Items',
  data: types.map((type) => ({ name: WatchlistType[type], value: items.value.filter((item) => item.type === type).length })),
}));
const watchedItemsInfo = computed<ChartInfo>(() => ({
  title: 'Watchlist Items',
  data: types.reduce((acc: ChartData[], type) => [...acc,
    { name: WatchlistType[type], value: items.value.filter((item) => item.type === type).length },
    { name: `${WatchlistType[type]} watched`, value: items.value.filter((item) => item.type === type && item.watched).length },
  ], []),
}));
store.dispatch('getWatchList');
</script>

<template>
  <section class="settings">
    <h2>Settings & Statistics</h2>

    <p>
      See
      <router-link to="/settings/incomplete">incomplete items</router-link>(movies with N/A for runttime, series without seasons, etc.). See a pie chart for item types, and a bar chart for watched items.
    </p>
    <pie-chart :chartInfo="itemsInfo"></pie-chart>
    <bar-chart :chartInfo="watchedItemsInfo"></bar-chart>
  </section>
</template>
