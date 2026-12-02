<script setup lang="ts">
import { computed } from 'vue';
import { useStore } from 'vuex';
import type { WatchlistItems } from '@/services/WatchItemFactory';
import WatchListItem from '@/components/list/WatchListItem.vue';

const props = defineProps<{ item: WatchlistItems }>();
const store = useStore();
const franchise = computed(() => store.getters.getItemFranchise(props.item));
const items = computed(() => franchise.value ? store.getters.franchiseItems(franchise.value.items) : []);
</script>

<template>
  <section class="item-franchise-view" v-if="franchise">
    <h3>Franchise</h3>
    <h4 v-text="franchise.name"></h4>

    <ul class="list">
      <watch-list-item v-for="item in items" :item="item" :key="item.imdbID"></watch-list-item>
    </ul>
  </section>
</template>
