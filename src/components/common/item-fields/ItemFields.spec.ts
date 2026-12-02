import { defineComponent, h, ref } from 'vue';
import { flushPromises, mount } from '@vue/test-utils';
import ItemFields from './ItemFields.vue';
import { WatchItemFactory, type WatchlistItems } from '@/services/WatchItemFactory';
import { WatchlistType } from '@/core/models/BaseModel';
import store from '@/store';

it('keeps form edits and type changes in sync with the parent model', async () => {
  const model = ref<WatchlistItems>(WatchItemFactory.new());
  const wrapper = mount(defineComponent({
    setup() {
      return () => h(ItemFields, {
        modelValue: model.value,
        'onUpdate:modelValue': (value: WatchlistItems) => { model.value = value; },
      });
    },
  }), {
    global: { plugins: [store], directives: { focus: {} } },
  });

  await wrapper.get('input[name="title"]').setValue('Example');
  expect(model.value.title).toBe('Example');
  await wrapper.get('input[placeholder="Actor"]').setValue('An actor');
  expect('actors' in model.value && model.value.actors).toEqual(['An actor']);

  await wrapper.get('.choice-input .invisible').trigger('click');
  const game = wrapper.findAll('.choice-list li').find((item) => item.text() === 'Game');
  expect(game).toBeDefined();
  await game!.trigger('click');
  await flushPromises();
  expect(model.value.type).toBe(WatchlistType.Game);
  expect(model.value.title).toBe('Example');
  expect(wrapper.find('input[placeholder="FPS"]').exists()).toBe(true);
});

it('propagates series finished state to the parent', async () => {
  const model = ref<WatchlistItems>(WatchItemFactory.new(WatchlistType.Series));
  const wrapper = mount(defineComponent({
    setup() {
      return () => h(ItemFields, {
        modelValue: model.value,
        'onUpdate:modelValue': (value: WatchlistItems) => { model.value = value; },
      });
    },
  }), {
    global: { plugins: [store], directives: { focus: {} } },
  });

  await wrapper.get('input[type="checkbox"]').setValue(true);
  expect('finished' in model.value && model.value.finished).toBe(true);
});
