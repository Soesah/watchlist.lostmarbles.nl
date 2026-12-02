<script setup lang="ts">
import { computed } from "vue";
import { useStore } from "vuex";
import ListFilter from "@/components/list-filter/ListFilter.vue";
import ListSorter from "@/components/list-sorter/ListSorter.vue";
import WatchListItem from "@/components/list/WatchListItem.vue";
import WatchListFranchise from "@/components/list/WatchListFranchise.vue";
import { WatchlistItems } from "@/services/WatchItemFactory";
import { WatchlistType } from "@/core/models/BaseModel";
import { Franchise } from "@/models/FranchiseModel";

const store = useStore();
const filteredItems = computed(
  () => store.getters.filteredItems as WatchlistItems[]
);
const filteredItemCount = computed(
  () => store.getters.filteredItemCount as number
);

store.dispatch("getWatchList");

function isFranchise(item: WatchlistItems): item is Franchise {
  return item.type === WatchlistType.Franchise;
}
</script>

<template>
  <section class="watch-list">
    <p>
      Showing
      <strong>{{ filteredItemCount }}</strong> movies, series, games and documentaries.
    </p>
    <ListSorter></ListSorter>
    <ListFilter></ListFilter>
    <ul class="list">
      <template v-for="item in filteredItems" :key="item.imdbID">
        <WatchListFranchise v-if="isFranchise(item)" :item="item"></WatchListFranchise>
        <WatchListItem v-else :item="item"></WatchListItem>
      </template>
    </ul>
  </section>
</template>
