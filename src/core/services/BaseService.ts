import ajax from '@/core/services/ajax';

export class BaseService {
  public ajax: typeof ajax;

  constructor() {
    this.ajax = ajax;
  }
}
