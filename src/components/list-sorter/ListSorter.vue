<script setup lang="ts">
import { computed } from "vue";
import { useStore } from "vuex";
import { WatchItemFactory, Sort } from "@/services/WatchItemFactory";

const store = useStore<{ sortOptions: string[] }>();
const options = computed<Sort[]>(() => WatchItemFactory.getSortOptions());
const sortOptions = computed(() => store.state.sortOptions);

function toggleItemSorting(option: string) {
  if (option !== "Name") {
    store.commit("toggleItemSorting", option);
  }
}
</script>

<template>
  <div class="sorting" v-if="options">
    Sort by
    <ul>
      <li v-for="option in options" :key="option.name">
        <a
          href="#"
          :class="{ active: sortOptions.includes(option.name), disabled: option.name === 'Name' }"
          @click.prevent="toggleItemSorting(option.name)"
          v-text="option.name"
        ></a>
      </li>
    </ul>
  </div>
</template>
