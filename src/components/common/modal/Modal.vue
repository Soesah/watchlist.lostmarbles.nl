<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from "vue";
import { modalEvents, type ModalData } from "@/components/common/modal/modal";

const data = ref<ModalData | null>(null);
const show = computed(() => !!data.value);
const open = (modalData: ModalData) => {
  data.value = modalData;
};
const close = () => {
  data.value = null;
};

modalEvents.on("openModal", open);
modalEvents.on("closeModal", close);

onBeforeUnmount(() => {
  modalEvents.off("openModal", open);
  modalEvents.off("closeModal", close);
});
</script>

<template>
  <div class="modal-container" v-if="data">
    <section class="modal" :class="{show: show}">
      <component :is="data.modal" @close="close" :data="data"></component>
    </section>
  </div>
</template>
