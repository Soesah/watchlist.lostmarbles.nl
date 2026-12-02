<script setup lang="ts">
import { ref, watch } from "vue";

const props = withDefaults(
  defineProps<{
    label?: string;
    placeholder?: string;
    modelValue?: string[];
  }>(),
  {
    label: "Label",
    modelValue: () => []
  }
);
const emit = defineEmits<{
  (event: "update:modelValue", value: string[]): void;
}>();

function getList(): string[] {
  let list = props.modelValue;
  if (!list.length) {
    list = [""];
  }
  return list;
}

const items = ref<string[]>([...getList()]);

watch(
  () => props.modelValue,
  () => {
    items.value = [...getList()];
  }
);

function update() {
  let list = items.value;
  if (list.join() === "") {
    list = [];
  }
  emit("update:modelValue", list);
}

function addItem() {
  items.value.push("");
  update();
}

update();
</script>

<template>
  <div class="form-item">
    <label v-text="label"></label>
    <ul class="list-input-items">
      <li v-for="(item, index) in items" :key="index">
        <input type="text" :placeholder="placeholder" v-model="items[index]" @input="update" />
        <button
          class="option add-button"
          type="button"
          @click="addItem"
          v-show="index === items.length - 1"
        >
          <i class="icon icon-plus"></i>
        </button>
      </li>
    </ul>
  </div>
</template>
