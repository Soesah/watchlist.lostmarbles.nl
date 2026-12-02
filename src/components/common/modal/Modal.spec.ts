import { mount } from '@vue/test-utils';
import { nextTick } from 'vue';
import { vi } from 'vitest';
import Modal from './Modal.vue';
import { modalEvents } from './modal';
import ConfirmDeleteModal from '@/components/edit/ConfirmDeleteModal.vue';

it('opens and confirms a modal, then unsubscribes on unmount', async () => {
  const confirm = vi.fn();
  const wrapper = mount(Modal, {
    global: { components: { ConfirmDeleteModal } },
  });

  modalEvents.emit('openModal', {
    modal: 'confirm-delete-modal',
    name: 'Example',
    confirm,
  });
  await nextTick();
  expect(wrapper.text()).toContain('Example');
  await wrapper.get('button.danger').trigger('click');
  expect(confirm).toHaveBeenCalledOnce();
  expect(wrapper.find('.modal-container').exists()).toBe(false);

  wrapper.unmount();
  expect(modalEvents.all.get('openModal')).toHaveLength(0);
  expect(modalEvents.all.get('closeModal')).toHaveLength(0);
});
