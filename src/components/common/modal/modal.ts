import mitt from 'mitt';

export interface ModalData {
  modal: string;
  name: string;
  confirm: () => void;
  cancel?: () => void;
}

export const modalEvents = mitt<{
  openModal: ModalData;
  closeModal: undefined;
}>();
