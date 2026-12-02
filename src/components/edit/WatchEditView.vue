<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useStore } from 'vuex';
import { WatchItemFactory, type WatchlistItems } from '@/services/WatchItemFactory';
import ItemFields from '@/components/common/item-fields/ItemFields.vue';
import { modalEvents } from '@/components/common/modal/modal';

const store = useStore();
const route = useRoute();
const router = useRouter();
const item = ref<WatchlistItems>(WatchItemFactory.new());
let nav: string | undefined;
function clearNav() {
  if (nav && store.state.navigation.some((entry: { to: string }) => entry.to === nav)) store.commit('removeNav', nav);
  nav = undefined;
}
watch(() => store.state.item, (value) => {
  if (value?.title && value.path === route.params.path) item.value = value.clone();
}, { immediate: true });
watch(() => route.params.path, (path, _, onCleanup) => {
  let active = true;
  onCleanup(() => { active = false; clearNav(); });
  store.dispatch('getItemByPath', path).then((value: WatchlistItems) => {
    if (!active || !value) return;
    nav = '/edit/' + value.path;
    store.commit('addNav', { name: 'Edit ' + value.title, to: nav });
  });
}, { immediate: true });
onBeforeUnmount(clearNav);
async function edit() {
  await store.dispatch('editItem', item.value);
  await store.dispatch('getWatchList');
  router.go(-1);
}
function remove() {
  modalEvents.emit('openModal', { modal: 'confirm-delete-modal', name: item.value.title, confirm: onConfirmDelete });
}
async function onConfirmDelete() {
  await store.dispatch('removeItem', item.value);
  router.push('/');
}
function back() { router.go(-1); }
function getTypeName(value: WatchlistItems) { return WatchItemFactory.getTypeName(value).toLowerCase(); }
</script>

<template>
  <form class="form" @submit.prevent="edit">
    <h2>Edit</h2>
    <p>
      Update and complete the information for this
      <span v-text="getTypeName(item)"></span>
    </p>

    <item-fields v-model="item"></item-fields>

    <div class="buttons">
      <button type="submit">Edit</button>
      <button type="button" class="danger" @click.prevent="remove">Delete</button>
      <button type="button" class="option" @click.prevent="back">Cancel</button>
    </div>
  </form>
</template>
