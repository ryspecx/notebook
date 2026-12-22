import type {
  Category,
  ExportResult,
  ImportResult,
  LoginUser,
  Meta,
  Note,
  NotePayload,
  NoteQuery,
  Tag,
  User,
} from './types';

/** 接口请求错误，携带 HTTP 状态码。 */
export class ApiError extends Error {
  status: number;

  constructor(message: string, status: number) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
  }
}

/** 未登录事件名称，供全局监听后跳转登录页。 */
export const UNAUTHORIZED_EVENT = 'notebook:unauthorized';

/** 统一请求封装，自动处理 JSON、Cookie 与错误。 */
async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const headers = new Headers(init?.headers);
  if (init?.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }

  const response = await fetch(`/api${path}`, {
    credentials: 'include',
    ...init,
    headers,
  });

  if (!response.ok) {
    let message = `请求失败（${response.status}）`;
    try {
      const data = (await response.json()) as { error?: string };
      if (data.error) {
        message = data.error;
      }
    } catch {
      // 非 JSON 响应时使用默认提示。
    }
    if (response.status === 401 && path !== '/auth/login' && path !== '/auth/register') {
      window.dispatchEvent(new Event(UNAUTHORIZED_EVENT));
    }
    throw new ApiError(message, response.status);
  }

  return (await response.json()) as T;
}

/** 将查询条件序列化为查询字符串。 */
function toQueryString(query: NoteQuery): string {
  const params = new URLSearchParams();
  if (query.categoryId !== null && query.categoryId !== undefined) {
    params.set('categoryId', String(query.categoryId));
  }
  if (query.tagId !== null && query.tagId !== undefined) {
    params.set('tagId', String(query.tagId));
  }
  if (query.q) {
    params.set('q', query.q);
  }
  const value = params.toString();
  return value ? `?${value}` : '';
}

/** 后端接口集合。 */
export const api = {
  meta: () => request<Meta>('/meta'),

  me: () => request<User>('/auth/me'),
  users: () => request<LoginUser[]>('/auth/users'),
  login: (username: string, password: string) =>
    request<User>('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    }),
  register: (username: string, password: string, displayName: string) =>
    request<User>('/auth/register', {
      method: 'POST',
      body: JSON.stringify({ username, password, displayName }),
    }),
  logout: () => request<{ ok: boolean }>('/auth/logout', { method: 'POST' }),

  categories: () => request<Category[]>('/categories'),
  createCategory: (name: string) =>
    request<Category>('/categories', { method: 'POST', body: JSON.stringify({ name }) }),
  deleteCategory: (id: number) =>
    request<{ ok: boolean }>(`/categories/${id}`, { method: 'DELETE' }),

  tags: () => request<Tag[]>('/tags'),
  createTag: (name: string) =>
    request<Tag>('/tags', { method: 'POST', body: JSON.stringify({ name }) }),
  deleteTag: (id: number) => request<{ ok: boolean }>(`/tags/${id}`, { method: 'DELETE' }),

  notes: (query: NoteQuery = {}) => request<Note[]>(`/notes${toQueryString(query)}`),
  note: (id: number) => request<Note>(`/notes/${id}`),
  createNote: (payload: NotePayload) =>
    request<Note>('/notes', { method: 'POST', body: JSON.stringify(payload) }),
  updateNote: (id: number, payload: NotePayload) =>
    request<Note>(`/notes/${id}`, { method: 'PUT', body: JSON.stringify(payload) }),
  deleteNote: (id: number) => request<{ ok: boolean }>(`/notes/${id}`, { method: 'DELETE' }),

  exportNotes: () => request<ExportResult>('/notes/export', { method: 'POST' }),
  importNotes: () => request<ImportResult>('/notes/import', { method: 'POST' }),
};

/** 提取错误对象中的可读提示。 */
export function errorMessage(error: unknown): string {
  if (error instanceof Error && error.message) {
    return error.message;
  }
  return '操作失败，请稍后重试';
}
