<script setup lang="ts">
import { computed } from "vue";
import { useStore } from "vuex";
import { MessageType, type Message } from "@/services/MessageService";

const props = defineProps<{ name?: string }>();
const store = useStore();
const messages = computed(() => store.state.messages);

function type(messageType: MessageType): string {
  return MessageType[messageType].toLowerCase();
}

function dismiss(id: Message["id"]) {
  store.dispatch("dismiss", id);
}
</script>

<template>
  <section :class="'messages ' + props.name" v-if="messages && messages.length">
    <div v-for="message in messages" :class="'message ' + type(message.type)" :key="message.id">
      <i :class="'icon icon-' + type(message.type)"></i>
      <p v-text="message.text"></p>
      <button type="button" @click="dismiss(message.id)">
        <i class="icon icon-delete"></i>
      </button>
    </div>
  </section>
</template>
