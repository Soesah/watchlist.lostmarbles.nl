import { mount, flushPromises } from '@vue/test-utils';
import WatchlistApp from './WatchlistApp.vue';
import ConfirmDeleteModal from '@/components/edit/ConfirmDeleteModal.vue';
import router from './router';
import store from './store';
import { WatchItemFactory } from '@/services/WatchItemFactory';
import { Movie } from '@/models/MovieModel';

it('navigates between items and updates the edit navigation', async () => {
  const first = WatchItemFactory.new();
  if (!(first instanceof Movie)) throw new Error('Expected a movie');
  first.title = 'First';
  first.year = 2000;
  const second = WatchItemFactory.new();
  if (!(second instanceof Movie)) throw new Error('Expected a movie');
  second.title = 'Second';
  second.year = 2001;
  store.commit('setItems', [first, second]);
  store.commit('setItem', {});
  store.state.navigation.splice(0);

  await router.push('/');
  await router.isReady();
  const wrapper = mount(WatchlistApp, {
    global: {
      plugins: [store, router],
      components: { ConfirmDeleteModal },
      directives: { focus: {} },
    },
  });
  await flushPromises();
  expect(wrapper.text()).toContain('First');

  await router.push(`/view/${first.path}`);
  await flushPromises();
  expect(wrapper.get('h2').text()).toBe('First');
  expect(store.state.navigation.map((entry) => entry.to)).toContain(`/edit/${first.path}`);

  await router.push(`/view/${second.path}`);
  await flushPromises();
  expect(wrapper.get('h2').text()).toBe('Second');
  expect(store.state.navigation.map((entry) => entry.to)).toEqual([`/edit/${second.path}`]);

  wrapper.unmount();
  expect(store.state.navigation).toHaveLength(0);
});
