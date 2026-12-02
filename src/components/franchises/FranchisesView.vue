<script setup lang="ts">
import { computed, onBeforeUnmount } from 'vue';
import { useStore } from 'vuex';
import { Franchise } from '@/models/FranchiseModel';
import type { WatchlistItems } from '@/services/WatchItemFactory';

const store = useStore();
const franchises = computed(() => store.getters.franchises);
const nav = '/franchises/add/';
let active = true;
let navAdded = false;
store.dispatch('getWatchList').then(() => {
  if (!active) return;
  store.commit('addNav', { name: 'Add a franchise', to: nav });
  navAdded = true;
});
onBeforeUnmount(() => {
  active = false;
  if (navAdded && store.state.navigation.some((entry: { to: string }) => entry.to === nav)) store.commit('removeNav', nav);
});
function isWatched(franchise: Franchise): boolean {
  return store.getters.franchiseItems(franchise.items).reduce(
    (acc: boolean, item: WatchlistItems) => acc && item.watched, true,
  );
}
</script>

<template>
  <section class="franchises">
    <h2>Franchises</h2>
    <p>A list of franchises.</p>

    <ul class="list">
      <li
        v-for="franchise in franchises"
        :franchise="franchise"
        :key="franchise.imdbID"
        class="item"
        :class="{'franchise-watched': isWatched(franchise)}"
      >
        <router-link :to="'/view/franchise/' + franchise.path">
          <h6 v-text="franchise.name"></h6>
          <span class="bracketed" v-text="franchise.items.length"></span>
        </router-link>
      </li>
    </ul>
  </section>
</template>
