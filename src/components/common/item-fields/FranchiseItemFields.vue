<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useStore } from "vuex";
import { WatchItemFactory, type WatchlistItems } from "@/services/WatchItemFactory";
import { Franchise } from "@/models/FranchiseModel";

const props = defineProps<{ modelValue?: Franchise }>();
const emit = defineEmits<{
  (event: "update:modelValue", value: Franchise): void;
}>();
const store = useStore<any>();
const franchise = ref<Franchise>(
  WatchItemFactory.create(props.modelValue as any) as Franchise
);
const search = ref("");
const suggestions = ref<any[]>([]);
const choice = ref<WatchlistItems | null>(null);
const items = computed(() => store.getters.franchiseItems(franchise.value.items));

watch(
  () => props.modelValue,
  () => {
    franchise.value = WatchItemFactory.create(props.modelValue as any) as Franchise;
  },
  { deep: true }
);

function update() {
  emit("update:modelValue", franchise.value);
}

function searchItem() {
  if (search.value) {
    suggestions.value = store.getters.searchItems(
      search.value,
      franchise.value.items
    );
  } else {
    suggestions.value = [];
  }
}

function clear() {
  choice.value = null;
  suggestions.value = [];
}

function chooseItem(evt: Event, item: any) {
  choice.value = item;
  search.value = "";
  evt.preventDefault();
}

function chooseAll(evt: Event) {
  suggestions.value.forEach((suggestion) => {
    franchise.value.addItem(suggestion);
  });
  update();
  search.value = "";
  searchItem();
  evt.preventDefault();
}

function addItem() {
  if (choice.value !== null) {
    const item = choice.value;
    franchise.value.addItem(item);
    update();
    searchItem();
  }
  choice.value = null;
}

function removeItem(item: any) {
  franchise.value.removeItem(item);
}

function getTypeName(item: any) {
  return WatchItemFactory.getTypeName(item);
}
</script>

<template>
  <section class="item-fields">
    <div class="form-item form-item-required">
      <label>Name</label>
      <input
        type="text"
        required="true"
        v-focus
        placeholder="Name"
        v-model="franchise.name"
        @input="update"
      />
    </div>
    <div class="form-item form-item-name">
      <label>Search</label>
      <div class="form-input-group">
        <input type="text" v-if="choice" name="name" @keydown.esc="clear" v-model="choice.title" />
        <input
          type="text"
          v-if="!choice"
          name="name"
          autocomplete="off"
          placeholder="Search"
          v-model="search"
          @input="searchItem"
        />
        <button
          class="search-button action"
          type="button"
          @click="addItem"
          :disabled="!choice"
        >
          <i class="icon icon-plus"></i>
        </button>
        <ul class="suggestions" v-show="suggestions.length && !choice">
          <li v-for="(suggestion, index) in suggestions" :key="`${suggestion.title}-${index}`">
            <a href="#" @click="chooseItem($event, suggestion)">
              <i :class="'icon icon-' + getTypeName(suggestion)"></i>
              <span v-text="suggestion.title + '(' + suggestion.year + ')'"></span>
            </a>
          </li>
          <li class="suggestions-button">
            <button type="button" class="action" @click="chooseAll">Add all</button>
          </li>
        </ul>
      </div>
    </div>
    <div class="form-item" v-show="items.length">
      <label>Items</label>
      <ul class="franchise-items list">
        <li v-for="item in items" :key="item.imdbId">
          <p>
            <i :class="'icon icon-' + getTypeName(item)"></i>
            <span v-text="item.title"></span>
            <a href="#" @click.prevent="removeItem(item)" class="icon icon-delete"></a>
          </p>
        </li>
      </ul>
    </div>
  </section>
</template>
