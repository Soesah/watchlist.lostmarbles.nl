<script setup lang="ts">
import { computed } from 'vue';
import { useStore } from 'vuex';
import type { WatchlistItems } from '@/services/WatchItemFactory';
import { WatchlistType } from '@/core/models/BaseModel';
import WatchListItem from '@/components/list/WatchListItem.vue';
import WatchListFranchise from '@/components/list/WatchListFranchise.vue';

const store = useStore();
const incompletes = computed(() => store.state.items.filter((item: WatchlistItems) =>
  !~~item.imdbID.indexOf('NON-IMDB-ID') && item.type !== WatchlistType.Franchise,
));
store.dispatch('getWatchList');
function componentType(item: WatchlistItems) {
  return item.type === WatchlistType.Franchise ? WatchListFranchise : WatchListItem;
}
</script>

<template>
  <section class="settings">
    <h2>Incomplete Items</h2>

    <p>See incomplete items (movies with N/A for runttime, series without seasons, etc.).</p>

    <section>
      <h3>Items without imdbId</h3>
      <ul class="list">
        <component
          :is="componentType(item)"
          v-for="item in incompletes"
          :item="item"
          :key="item.imdbID"
        ></component>
      </ul>
    </section>
  </section>
</template>
