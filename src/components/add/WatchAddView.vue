<script setup lang="ts">
import { ref, watch } from 'vue';
import { useRouter } from 'vue-router';
import { useStore } from 'vuex';
import { WatchItemFactory, type WatchlistItems } from '@/services/WatchItemFactory';
import ItemFields from '@/components/common/item-fields/ItemFields.vue';

const store = useStore();
const router = useRouter();
const item = ref(WatchItemFactory.new());
const doubles = ref<WatchlistItems[]>([]);

watch(() => item.value.title, (title) => {
  doubles.value = [];
  if (title && title.length > 2) {
    const suggestions = store.state.items.filter((entry: WatchlistItems) =>
      entry.title.toLowerCase().indexOf(title.toLowerCase()) !== -1,
    );
    suggestions.sort((a: WatchlistItems, b: WatchlistItems) => {
      if (a.title.toLowerCase().indexOf(title) === b.title.toLowerCase().indexOf(title)) {
        return a.title.length < b.title.length ? -1 : 1;
      } else if (a.title.toLowerCase().indexOf(title) === 0) {
        return -1;
      } else if (b.title.toLowerCase().indexOf(title) === 0) {
        return 1;
      }
      return a.year < b.year ? -1 : 1;
    });
    doubles.value = suggestions.slice(0, 3);
  }
});

store.dispatch('getWatchList');
async function add() {
  await store.dispatch('addItem', item.value);
  router.push(`/view/${item.value.path}`);
}
function back() { router.go(-1); }
function getTypeName(entry: WatchlistItems) { return WatchItemFactory.getTypeName(entry); }
</script>

<template>
  <form class="form" @submit.prevent="add">
    <h2>Add</h2>
    <p>Add a movie, documentary or series to the watchlist</p>

    <item-fields v-model="item"></item-fields>

    <div class="message form-message warning" v-if="doubles.length">
      <i class="icon icon-warning"></i>
      <div class="message-content">
        <p>Did you mean the following?</p>
        <ul>
          <li v-for="double in doubles" :key="double.imdbID">
            <span v-text="double.title"></span>
            <span class="bracketed" v-text="double.year"></span>,
            <span v-text="getTypeName(double)"></span>
          </li>
        </ul>
      </div>
    </div>

    <div class="buttons">
      <button type="submit">Add</button>
      <button type="button" class="option" @click.prevent="back">Cancel</button>
    </div>
  </form>
</template>
