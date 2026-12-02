<script setup lang="ts">
import { ref, watch } from "vue";
import type { Type } from "@/services/WatchItemFactory";

const props = defineProps<{
  modelValue?: number | string | null;
  items: Type[];
}>();
const emit = defineEmits<{
  (event: "update:modelValue", value: number | string | null): void;
}>();
const item = ref<number | string | null>(null);
const open = ref(false);
const focussed = ref(0);

watch(
  () => props.modelValue,
  (value) => {
    item.value = value ?? null;
  }
);

function update() {
  emit("update:modelValue", item.value);
}

function toggleList() {
  open.value = !open.value;
  focussed.value = open.value ? 0 : -1;
}

function close() {
  open.value = false;
}

function blur() {
  setTimeout(() => close(), 250);
}

function choose() {
  if (open.value) {
    chooseItem(focussed.value);
  }
}

function chooseItem(index: number) {
  const selected = props.items[index];
  item.value = selected ? selected.value : null;
  update();
  close();
}

function getName(_value: number | string | null): string {
  const selected = props.items.find(
    (option) => option.value === props.modelValue
  );
  return selected ? selected.name : "";
}

function focusClass(index: number) {
  return index === focussed.value ? "choice-focus" : "";
}

function next() {
  if (!open.value) {
    toggleList();
    return;
  }
  focussed.value++;
  if (focussed.value > props.items.length - 1) {
    focussed.value = 0;
  }
}

function previous() {
  focussed.value--;
  if (focussed.value < 0) {
    focussed.value = props.items.length - 1;
  }
}
</script>

<template>
  <div :class="['choice-input ', {'choice-input-open': open}]">
    <input
      class="visible"
      type="text"
      readonly
      :value="getName(item)"
      @keydown.prevent.esc="close"
      @keydown.prevent.enter="choose"
      @keydown.prevent.up="previous"
      @keydown.prevent.down="next"
    >
    <input
      class="invisible"
      type="text"
      tabindex="-1"
      readonly
      :value="item"
      @click="toggleList"
      @blur.prevent="blur"
      @keydown.prevent.esc="close"
      @keydown.prevent.space="choose"
      @keydown.prevent.enter="choose"
      @keydown.prevent.up="previous"
      @keydown.prevent.down="next"
    >
    <ul class="choice-list" v-if="open">
      <li
        v-for="(item, index) in items"
        :key="item.name"
        :class="focusClass(index)"
        :value="item.value"
        v-text="item.name"
        @click.stop.prevent="chooseItem(index)"
      ></li>
    </ul>
  </div>
</template>
