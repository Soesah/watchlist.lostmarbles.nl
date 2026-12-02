<script setup lang="ts">
interface ConfirmData {
  name: string;
  confirm: () => void;
  cancel?: () => void;
}
const props = defineProps<{ data: ConfirmData }>();
const emit = defineEmits<{ (event: 'close'): void }>();
function confirm() {
  props.data.confirm();
  emit('close');
}
function cancel() {
  props.data.cancel?.();
  emit('close');
}
</script>

<template>
  <section class="modal-content">
    <h2>Delete</h2>
    <p>Are you sure you want to delete <span>{{ data.name }}</span></p>
    <div class="buttons">
      <button class="danger" type="button" @click="confirm"><span>Confirm</span></button>
      <button class="option" type="button" @click="cancel"><span>Cancel</span></button>
    </div>
  </section>
</template>
