<script setup lang="ts">
import { computed } from "vue";
import { useStore } from "vuex";
import { Franchise } from "@/models/FranchiseModel";
import WatchListItem from "@/components/list/WatchListItem.vue";
import { WatchlistItemsPure } from "@/services/WatchItemFactory";

const props = defineProps<{ item: Franchise }>();
const store = useStore();

const items = computed(
  () => store.getters.franchiseItems(props.item.items) as WatchlistItemsPure[]
);
const watched = computed(
  () => items.value.filter((item) => !item.watched).length === 0
);
</script>

<template>
  <li :class="['item franchise', { 'franchise-watched': watched }]">
    <router-link :to="'/view/franchise/' + item.path">
      <h6 v-text="item.name"></h6>
      <span class="bracketed" v-text="item.items.length"></span>
    </router-link>
    <ul class="list franchise-list">
      <WatchListItem
        v-for="subitem in items"
        :item="subitem"
        :key="subitem.imdbID"
      ></WatchListItem>
    </ul>
  </li>
</template>
