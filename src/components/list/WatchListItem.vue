<script setup lang="ts">
import { useStore } from "vuex";
import {
  WatchItemFactory,
  WatchlistItemsPure
} from "@/services/WatchItemFactory";

defineProps<{ item: WatchlistItemsPure }>();

const store = useStore();

function toggleWatched(item: WatchlistItemsPure, evt: MouseEvent) {
  store.dispatch("toggleWatched", item);
  evt.preventDefault();
  evt.stopPropagation();
}
</script>

<template>
  <li :class="['item movie', { 'movie-watched': item.watched }]">
    <router-link :to="'/view/' + item.path">
      <h6>{{ item.title }}</h6>
      <span class="bracketed" v-html="item.year"></span>
      <i
        :class="'icon icon-' + WatchItemFactory.getTypeName(item).toLowerCase()"
        @click="toggleWatched(item, $event)"
      ></i>
    </router-link>
  </li>
</template>
