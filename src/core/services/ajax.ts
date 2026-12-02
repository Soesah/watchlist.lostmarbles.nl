export interface AjaxResponse<T = any> {
  data: T;
  status: number;
  statusText: string;
}

export class AjaxError extends Error {
  public response: AjaxResponse;

  constructor(response: AjaxResponse) {
    super(response.statusText || `Request failed with status ${response.status}`);
    this.name = 'AjaxError';
    this.response = response;
  }
}

async function request<T = any>(
  method: string,
  url: string,
  body?: unknown,
): Promise<AjaxResponse<T>> {
  const options: RequestInit = {
    method,
    headers: { Accept: 'application/json, text/plain, */*' },
  };
  if (body !== undefined) {
    options.headers = {
      ...options.headers,
      'Content-Type': 'application/json',
    };
    options.body = JSON.stringify(body);
  }

  const response = await fetch(url, options);
  const responseText = await response.text();
  let data: unknown = responseText;

  if (responseText) {
    try {
      data = JSON.parse(responseText);
    } catch {
      data = responseText;
    }
  }

  const result: AjaxResponse<T> = {
    data: data as T,
    status: response.status,
    statusText: response.statusText,
  };

  if (!response.ok) {
    throw new AjaxError(result);
  }

  return result;
}

const ajax = {
  get: <T = any>(url: string) => request<T>('GET', url),
  post: <T = any>(url: string, body?: unknown) =>
    request<T>('POST', url, body),
  put: <T = any>(url: string, body?: unknown) =>
    request<T>('PUT', url, body),
  delete: <T = any>(url: string) => request<T>('DELETE', url),
};

export default ajax;
