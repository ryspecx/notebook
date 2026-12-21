import { useState } from 'react';
import type { KeyboardEvent } from 'react';
import type { Tag } from '../types';
import { CloseIcon, PlusIcon } from './Icons';

/** 标签输入属性。 */
interface TagInputProps {
  value: string[];
  suggestions: Tag[];
  onChange: (tags: string[]) => void;
}

/** 标签输入框，支持创建新标签与选择已有标签。 */
export function TagInput({ value, suggestions, onChange }: TagInputProps) {
  const [input, setInput] = useState('');
  const [focused, setFocused] = useState(false);

  const keyword = input.trim();
  const matches = suggestions
    .filter(
      (tag) =>
        tag.name.toLowerCase().includes(keyword.toLowerCase()) &&
        !value.some((item) => item.toLowerCase() === tag.name.toLowerCase()),
    )
    .slice(0, 6);
  const canCreate =
    keyword.length > 0 &&
    !value.some((item) => item.toLowerCase() === keyword.toLowerCase()) &&
    !suggestions.some((tag) => tag.name.toLowerCase() === keyword.toLowerCase());

  const addTag = (name: string) => {
    const trimmed = name.trim();
    if (!trimmed) {
      return;
    }
    if (!value.some((item) => item.toLowerCase() === trimmed.toLowerCase())) {
      onChange([...value, trimmed]);
    }
    setInput('');
  };

  const removeTag = (name: string) => {
    onChange(value.filter((item) => item !== name));
  };

  const handleKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    if (event.key === 'Enter' || event.key === ',') {
      event.preventDefault();
      addTag(input);
    } else if (event.key === 'Backspace' && input === '' && value.length > 0) {
      removeTag(value[value.length - 1]);
    }
  };

  return (
    <div className="tag-input">
      {value.map((tag) => (
        <span key={tag} className="tag-input__chip">
          {tag}
          <button
            type="button"
            className="tag-input__remove"
            onClick={() => removeTag(tag)}
            aria-label={`移除标签 ${tag}`}
          >
            <CloseIcon size={9} />
          </button>
        </span>
      ))}
      <div className="tag-input__field">
        <input
          value={input}
          onChange={(event) => setInput(event.target.value)}
          onKeyDown={handleKeyDown}
          onFocus={() => setFocused(true)}
          onBlur={() => setFocused(false)}
          placeholder={value.length === 0 ? '添加标签…' : '继续添加…'}
          maxLength={32}
          aria-label="添加标签"
        />
      </div>
      {focused && (matches.length > 0 || canCreate) && (
        <div className="tag-input__dropdown">
          {canCreate && (
            <button
              type="button"
              className="tag-input__option tag-input__option--create"
              onMouseDown={(event) => event.preventDefault()}
              onClick={() => addTag(keyword)}
            >
              <PlusIcon size={11} />
              新建标签「{keyword}」
            </button>
          )}
          {matches.map((tag) => (
            <button
              key={tag.id}
              type="button"
              className="tag-input__option"
              onMouseDown={(event) => event.preventDefault()}
              onClick={() => addTag(tag.name)}
            >
              #{tag.name}
              <span className="tag-input__option-count">{tag.noteCount}</span>
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
