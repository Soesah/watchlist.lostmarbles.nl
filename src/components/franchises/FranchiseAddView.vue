<script setup lang="ts">
import { onBeforeUnmount, ref } from 'vue';
import { useRouter } from 'vue-router';
import { useStore } from 'vuex';
import { WatchItemFactory } from '@/services/WatchItemFactory';
import { WatchlistType } from '@/core/models/BaseModel';
import type { Franchise } from '@/models/FranchiseModel';
import FranchiseItemFields from '@/components/common/item-fields/FranchiseItemFields.vue';

const store = useStore();
const router = useRouter();
const franchise = ref(WatchItemFactory.new(WatchlistType.Franchise) as Franchise);
const nav = '/franchises/add/';
store.commit('addNav', { name: 'Add a franchise', to: nav });
store.dispatch('getWatchList');
onBeforeUnmount(() => {
  if (store.state.navigation.some((entry: { to: string }) => entry.to === nav)) store.commit('removeNav', nav);
});
async function add() { await store.dispatch('addItem', franchise.value); router.go(-1); }
function back() { router.go(-1); }
</script>

<template>
  <form class="form add-franchise" @submit.prevent="add">
    <h2>Add a franchise</h2>
    <p>Add a franchise to group movies, series and other.</p>

    <franchise-item-fields v-model="franchise"></franchise-item-fields>

    <div class="buttons">
      <button type="submit">Add</button>
      <button type="button" class="option" @click="back">Cancel</button>
    </div>
  </form>
</template>
