<script setup lang="ts">
import { computed, ref } from "vue";
import { useStore } from "vuex";
import {
  WatchItemFactory,
  Type,
  State
} from "@/services/WatchItemFactory";
import { Filter } from "../../store";
import { WatchlistType } from "../../core/models/BaseModel";

const store = useStore<{ filter: Filter }>();
const showMore = ref(false);
const filter = computed(() => store.state.filter);
const types = computed<Type[]>(() => WatchItemFactory.getTypeList());
const states = computed<State[]>(() => WatchItemFactory.getFilterStates());

function updateSearch(evt: Event) {
  const target = evt.target as HTMLInputElement | null;
  store.commit("setFilterSearch", target ? target.value : "");
}

function clear() {
  store.commit("setFilterSearch", "");
}

function toggleItemType(type: WatchlistType) {
  store.commit("toggleItemType", type);
}

function resetItemTypes() {
  store.commit("resetItemTypes");
}

function setItemState(state: boolean) {
  store.commit("setItemState", state);
}

function resetItemStates() {
  store.commit("resetItemStates");
}
</script>

<template>
  <div class="filters" v-if="filter">
    <div class="filter">
      <label>Filter by name</label>
      <div class="filter-row">
        <input
          type="text"
          placeholder="Filter"
          v-model="filter.search"
          @input="updateSearch($event)"
        >
        <button class="clear" @click="clear" v-show="filter.search != ''">
          <i class="icon icon-delete"></i>
        </button>
        <button
          type="button"
          :class="['advanced option icon-only ', {active: showMore}]"
          @click="showMore = !showMore;"
        >
          <i class="icon icon-cogs"></i>
        </button>
      </div>
    </div>
    <div class="filter" v-if="showMore">
      <label>Filter by type</label>
      <ul class="unselectable">
        <li>
          <a
            href="#"
            :class="{ active: filter.itemTypes.length === 0 }"
            @click.prevent="resetItemTypes();"
          >All</a>
        </li>
        <li v-for="type in types" :key="type.name">
          <a
            href="#"
            v-text="type.name"
            :class="{ active: filter.itemTypes.includes(type.value) }"
            @click.prevent="toggleItemType(type.value);"
          ></a>
        </li>
      </ul>
    </div>
    <div class="filter" v-if="showMore">
      <label>Watched</label>
      <ul class="unselectable">
        <li>
          <a
            href="#"
            :class="{ active: filter.itemStates.length === 0 }"
            @click.prevent="resetItemStates();"
          >Both</a>
        </li>
        <li v-for="state in states" :key="state.name">
          <a
            href="#"
            v-text="state.name"
            :class="{ active: filter.itemStates.includes(state.value) }"
            @click.prevent="setItemState(state.value);"
          ></a>
        </li>
      </ul>
    </div>
  </div>
</template>
