import { useMemo } from 'react';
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

/** Markdown 预览属性。 */
interface MarkdownPreviewProps {
  content: string;
}

/** 渲染经过净化、带语法高亮的 Markdown 内容。 */
export function MarkdownPreview({ content }: MarkdownPreviewProps) {
  const html = useMemo(() => {
    if (!content.trim()) {
      return '';
    }
    return DOMPurify.sanitize(markdown.parse(content, { async: false }) as string);
  }, [content]);

  if (!html) {
    return <p className="markdown-empty">预览区域是空的，从左侧开始写点什么吧。</p>;
  }

  return <div className="markdown-body" dangerouslySetInnerHTML={{ __html: html }} />;
}
