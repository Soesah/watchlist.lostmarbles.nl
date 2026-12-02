<script setup lang="ts">
import { computed, onBeforeUnmount, watch } from 'vue';
import { useRoute } from 'vue-router';
import { useStore } from 'vuex';
import WatchListItem from '@/components/list/WatchListItem.vue';
import type { Franchise } from '@/models/FranchiseModel';

const store = useStore();
const route = useRoute();
const franchise = computed(() => store.state.item as Franchise);
const items = computed(() => franchise.value?.items ? store.getters.franchiseItems(franchise.value.items) : []);
let nav: string | undefined;
function clearNav() {
  if (nav && store.state.navigation.some((entry: { to: string }) => entry.to === nav)) store.commit('removeNav', nav);
  nav = undefined;
}
watch(() => route.params.path, (path, _, onCleanup) => {
  let active = true;
  onCleanup(() => { active = false; clearNav(); });
  store.dispatch('getItemByPath', path).then((value: Franchise) => {
    if (!active || !value) return;
    nav = '/edit/franchise/' + value.path;
    store.commit('addNav', { name: 'Edit ' + value.name, to: nav });
  });
}, { immediate: true });
onBeforeUnmount(clearNav);
</script>

<template>
  <section class="view" v-if="franchise">
    <h2 v-text="franchise.name"></h2>

    <ul class="list">
      <watch-list-item v-for="item in items" :item="item" :key="item.imdbID"></watch-list-item>
    </ul>
  </section>
</template>
