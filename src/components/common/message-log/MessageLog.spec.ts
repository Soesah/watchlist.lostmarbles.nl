import { mount } from '@vue/test-utils';
import { nextTick } from 'vue';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import store from '@/store';
import watchlistService from '@/services/WatchlistService';
import { WatchItemFactory } from '@/services/WatchItemFactory';
import MessageLog from './MessageLog.vue';

describe('notification dismissal', () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(async () => {
    for (const message of [...store.state.messages]) {
      await store.dispatch('dismiss', message.id);
    }
    vi.clearAllTimers();
    vi.useRealTimers();
    vi.restoreAllMocks();
  });

  it.each(['toggleWatched', 'editItem'] as const)(
    'expires the progress and success notifications after %s',
    async (action) => {
      const item = WatchItemFactory.new();
      item.title = 'Example';
      store.commit('setItems', [item]);
      vi.spyOn(watchlistService, action === 'toggleWatched' ? 'toggle' : 'store')
        .mockResolvedValue({ status: true, message: 'Saved', data: item });
      const wrapper = mount(MessageLog, { global: { plugins: [store] } });

      await store.dispatch(action, item);
      await nextTick();
      expect(wrapper.findAll('.message')).toHaveLength(2);
      await vi.advanceTimersByTimeAsync(2000);
      await nextTick();
      expect(wrapper.findAll('.message')).toHaveLength(1);
      expect(wrapper.text()).toContain('Saved');
      await vi.advanceTimersByTimeAsync(500);
      await nextTick();
      expect(wrapper.findAll('.message')).toHaveLength(0);
      wrapper.unmount();
    },
  );

  it('closes only the selected message, even when identical messages overlap', async () => {
    const wrapper = mount(MessageLog, { global: { plugins: [store] } });
    await store.dispatch('success', 'Saved');
    await vi.advanceTimersByTimeAsync(1000);
    await store.dispatch('success', 'Saved');
    await nextTick();
    expect(wrapper.findAll('.message')).toHaveLength(2);

    await wrapper.findAll('button')[0].trigger('click');
    expect(wrapper.findAll('.message')).toHaveLength(1);
    await vi.advanceTimersByTimeAsync(1500);
    await nextTick();
    expect(wrapper.findAll('.message')).toHaveLength(1);
    await vi.advanceTimersByTimeAsync(1000);
    await nextTick();
    expect(wrapper.findAll('.message')).toHaveLength(0);
    wrapper.unmount();
  });

  it('preserves warning and error lifetimes and ignores unknown dismissal IDs', async () => {
    const wrapper = mount(MessageLog, { global: { plugins: [store] } });
    await store.dispatch('warning', 'Warning');
    await store.dispatch('error', 'Error');
    await store.dispatch('dismiss', 'unknown');
    await vi.advanceTimersByTimeAsync(4999);
    await nextTick();
    expect(wrapper.findAll('.message')).toHaveLength(2);
    await vi.advanceTimersByTimeAsync(1);
    await nextTick();
    expect(wrapper.text()).toContain('Error');
    expect(wrapper.text()).not.toContain('Warning');
    await vi.advanceTimersByTimeAsync(10000);
    await nextTick();
    expect(wrapper.findAll('.message')).toHaveLength(1);
    await wrapper.get('button').trigger('click');
    expect(wrapper.findAll('.message')).toHaveLength(0);
    wrapper.unmount();
  });
});
