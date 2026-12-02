import { vi } from 'vitest';
import store from './store';
import watchlistService from '@/services/WatchlistService';
import { WatchItemFactory, type WatchlistItems } from '@/services/WatchItemFactory';
import { Movie } from '@/models/MovieModel';

it('keeps the most recently requested item when loads finish out of order', async () => {
  const first = WatchItemFactory.new();
  if (!(first instanceof Movie)) throw new Error('Expected a movie');
  first.title = 'First';
  first.year = 2000;
  const second = WatchItemFactory.new();
  if (!(second instanceof Movie)) throw new Error('Expected a movie');
  second.title = 'Second';
  second.year = 2001;
  let resolveFirst!: (items: WatchlistItems[]) => void;
  let resolveSecond!: (items: WatchlistItems[]) => void;
  const load = vi.spyOn(watchlistService, 'load')
    .mockImplementationOnce(() => new Promise((resolve) => { resolveFirst = resolve; }))
    .mockImplementationOnce(() => new Promise((resolve) => { resolveSecond = resolve; }));
  store.commit('setItems', []);
  store.commit('setItem', {});

  try {
    const firstRequest = store.dispatch('getItemByPath', first.path);
    const secondRequest = store.dispatch('getItemByPath', second.path);
    resolveSecond([first, second]);
    await secondRequest;
    resolveFirst([first, second]);
    await firstRequest;
    expect(store.state.item.title).toBe('Second');
  } finally {
    load.mockRestore();
  }
});
