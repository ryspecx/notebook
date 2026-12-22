import { useEffect, useMemo, useRef } from 'react';
import DOMPurify from 'dompurify';
import hljs from 'highlight.js/lib/common';
import { Marked } from 'marked';
import { markedHighlight } from 'marked-highlight';

/** 带代码高亮的 Markdown 解析器，未知语言回退为纯文本。 */
const markdown = new Marked(
  markedHighlight({
    langPrefix: 'hljs language-',
    highlight(code, lang) {
      const language = lang && hljs.getLanguage(lang) ? lang : 'plaintext';
      return hljs.highlight(code, { language }).value;
    },
  }),
);
markdown.setOptions({ gfm: true, breaks: true });

/** 复制文本，仅使用异步剪贴板接口。 */
async function copyText(text: string): Promise<void> {
  if (!navigator.clipboard?.writeText) {
    throw new Error('当前环境不支持剪贴板');
  }
  await navigator.clipboard.writeText(text);
}

/** Markdown 预览属性。 */
interface MarkdownPreviewProps {
  content: string;
}

/** 渲染经过净化、带语法高亮的 Markdown 内容，并为代码块附加复制按钮。 */
export function MarkdownPreview({ content }: MarkdownPreviewProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const html = useMemo(() => {
    if (!content.trim()) {
      return '';
    }
    return DOMPurify.sanitize(markdown.parse(content, { async: false }) as string);
  }, [content]);

  useEffect(() => {
    const root = containerRef.current;
    if (!root) {
      return;
    }
    const timers: number[] = [];
    const removeListeners: (() => void)[] = [];

    root.querySelectorAll<HTMLPreElement>('pre').forEach((pre) => {
      if (pre.parentElement?.classList.contains('markdown-code')) {
        return;
      }
      const wrapper = document.createElement('div');
      wrapper.className = 'markdown-code';
      pre.replaceWith(wrapper);
      wrapper.appendChild(pre);

      const button = document.createElement('button');
      button.type = 'button';
      button.className = 'markdown-code__copy';
      button.textContent = '复制';
      button.setAttribute('aria-label', '复制代码块内容');

      const flash = (label: string) => {
        button.textContent = label;
        button.classList.toggle('is-done', label === '已复制');
        timers.push(
          window.setTimeout(() => {
            button.textContent = '复制';
            button.classList.remove('is-done');
          }, 1600),
        );
      };

      const handleClick = () => {
        void copyText(pre.textContent ?? '')
          .then(() => flash('已复制'))
          .catch(() => flash('复制失败'));
      };

      button.addEventListener('click', handleClick);
      removeListeners.push(() => button.removeEventListener('click', handleClick));
      wrapper.appendChild(button);
    });

    return () => {
      removeListeners.forEach((remove) => remove());
      timers.forEach((id) => window.clearTimeout(id));
    };
  }, [html]);

  if (!html) {
    return <p className="markdown-empty">预览区域是空的，从左侧开始写点什么吧。</p>;
  }

  return (
    <div
      ref={containerRef}
      className="markdown-body"
      dangerouslySetInnerHTML={{ __html: html }}
    />
  );
}
