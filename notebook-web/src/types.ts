/** 笔记内容格式。 */
export type NoteFormat = 'markdown' | 'text';

/** 用户信息。 */
export interface User {
  id: number;
  username: string;
  displayName: string;
  createdAt: string;
}

/** 登录页可选账号。 */
export interface LoginUser {
  username: string;
  displayName: string;
}

/** 笔记分类。 */
export interface Category {
  id: number;
  name: string;
  noteCount: number;
  createdAt: string;
}

/** 笔记标签。 */
export interface Tag {
  id: number;
  name: string;
  noteCount: number;
  createdAt: string;
}

/** 笔记。 */
export interface Note {
  id: number;
  title: string;
  content: string;
  format: NoteFormat;
  categoryId: number | null;
  category: string;
  tags: Tag[];
  createdAt: string;
  updatedAt: string;
}

/** 应用元信息。 */
export interface Meta {
  name: string;
  version: string;
  author: string;
  repository: string;
}

/** 笔记创建与更新载荷。 */
export interface NotePayload {
  title: string;
  content: string;
  format: NoteFormat;
  categoryId: number | null;
  tags: string[];
}

/** 笔记列表查询条件。 */
export interface NoteQuery {
  categoryId?: number | null;
  tagId?: number | null;
  q?: string;
}

/** 笔记导出结果。 */
export interface ExportResult {
  dir: string;
  count: number;
}

/** 笔记导入结果。 */
export interface ImportResult {
  imported: number;
  skipped: number;
  usedManifest: boolean;
}
