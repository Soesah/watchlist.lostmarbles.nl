import { createApp } from 'vue';
import WatchlistApp from './WatchlistApp.vue';
import ConfirmDeleteModal from '@/components/edit/ConfirmDeleteModal.vue';
import router from './router';
import store from './store';

const app = createApp(WatchlistApp);
app.directive('focus', {
  mounted(el: HTMLInputElement) {
    el.select();
  }
});

// global components
app.component('confirm-delete-modal', ConfirmDeleteModal);

app.use(router).use(store).mount('#app');
