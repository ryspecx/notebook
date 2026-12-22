import { useEffect, useRef, useState } from 'react';
import type { SubmitEvent } from 'react';
import { api, errorMessage } from '../api';
import { BookIcon, ChevronDownIcon, ExternalLinkIcon } from '../components/Icons';
import { useAuth } from '../context/authContext';
import type { LoginUser, Meta } from '../types';
import { initialOf } from '../utils/format';

/** 认证模式。 */
type Mode = 'login' | 'register';

/** 登录与注册页面。 */
export function AuthPage() {
  const { login, register } = useAuth();
  const [mode, setMode] = useState<Mode>('login');
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [displayName, setDisplayName] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [users, setUsers] = useState<LoginUser[]>([]);
  const [meta, setMeta] = useState<Meta | null>(null);
  const [pickerOpen, setPickerOpen] = useState(false);
  const passwordRef = useRef<HTMLInputElement>(null);
  const pickerRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    let active = true;
    api
      .meta()
      .then((data) => {
        if (active) {
          setMeta(data);
        }
      })
      .catch(() => {
        // 元信息加载失败时页脚保持为空，不影响登录。
      });
    return () => {
      active = false;
    };
  }, []);

  useEffect(() => {
    if (mode !== 'login') {
      return;
    }
    let active = true;
    api
      .users()
      .then((list) => {
        if (active) {
          setUsers(list);
        }
      })
      .catch(() => {
        // 账号列表加载失败不影响手动输入登录。
      });
    return () => {
      active = false;
    };
  }, [mode]);

  useEffect(() => {
    if (!pickerOpen) {
      return;
    }
    const closeOnOutside = (event: PointerEvent) => {
      if (!pickerRef.current?.contains(event.target as Node)) {
        setPickerOpen(false);
      }
    };
    document.addEventListener('pointerdown', closeOnOutside);
    return () => document.removeEventListener('pointerdown', closeOnOutside);
  }, [pickerOpen]);

  const switchMode = (next: Mode) => {
    setMode(next);
    setError('');
    setPickerOpen(false);
  };

  const pickUser = (name: string) => {
    setUsername(name);
    setError('');
    setPickerOpen(false);
    passwordRef.current?.focus();
  };

  const keyword = username.trim().toLowerCase();
  const matchedUsers = users.filter(
    (item) =>
      !keyword ||
      item.username.toLowerCase().includes(keyword) ||
      item.displayName.toLowerCase().includes(keyword),
  );

  const submit = async (event: SubmitEvent) => {
    event.preventDefault();
    setBusy(true);
    setError('');
    try {
      if (mode === 'login') {
        await login(username.trim(), password);
      } else {
        await register(username.trim(), password, displayName.trim());
      }
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="auth">
      <section className="auth__hero">
        <div className="auth__hero-top">
          <p className="auth__eyebrow">Personal Notebook · 个人知识库</p>
          <div className="auth__rules" aria-hidden="true">
            <span />
            <span />
            <span />
          </div>
        </div>

        <div className="auth__hero-main">
          <h1 className="auth__title">
            把念头，
            <br />
            写进<em>纸里</em>。
          </h1>
          <p className="auth__lead">
            一个安静的地方，安放你的想法、片段与长文。
            分类整理，标签串联，Markdown 随写随见。
          </p>
          <ul className="auth__facts">
            <li>
              <span className="auth__fact-index">01</span>
              分类与标签，让思绪有序
            </li>
            <li>
              <span className="auth__fact-index">02</span>
              Markdown 实时预览
            </li>
            <li>
              <span className="auth__fact-index">03</span>
              数据存于本地 SQLite (未加密)
            </li>
          </ul>
        </div>

        <div className="auth__hero-footer">
          <div className="auth__stamp" aria-hidden="true">
            <BookIcon size={16} />
            <span>私人笔记</span>
          </div>
          <div className="auth__meta">
            {meta && <span>{meta.version}</span>}
            {meta && <span>{meta.author}</span>}
            <a href="https://github.com/ryspecx/notebook" target="_blank" rel="noreferrer">
              ryspecx/notebook
              <ExternalLinkIcon size={11} />
            </a>
            <a href="https://github.com/ryspecx/spm" target="_blank" rel="noreferrer">
              ryspecx/spm
              <ExternalLinkIcon size={11} />
            </a>
          </div>
        </div>
      </section>

      <section className="auth__panel">
        <div className="auth-card">
          <header className="auth-card__head">
            <p className="auth-card__kicker">{mode === 'login' ? 'WELCOME BACK' : 'GET STARTED'}</p>
            <h2>{mode === 'login' ? '欢迎回来' : '创建你的笔记本'}</h2>
            <p className="auth-card__sub">
              {mode === 'login'
                ? '登录后继续打理你的笔记与灵感。'
                : '无需邮箱验证，注册后即可开始记录。'}
            </p>
          </header>

          <div className="auth-tabs" role="tablist" aria-label="登录或注册">
            <button
              type="button"
              role="tab"
              aria-selected={mode === 'login'}
              className={mode === 'login' ? 'is-active' : ''}
              onClick={() => switchMode('login')}
            >
              登录
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={mode === 'register'}
              className={mode === 'register' ? 'is-active' : ''}
              onClick={() => switchMode('register')}
            >
              注册
            </button>
          </div>

          <form className="auth-form" onSubmit={submit}>
            {mode === 'register' && (
              <label className="field">
                <span className="field__label">昵称（可选）</span>
                <input
                  value={displayName}
                  onChange={(event) => setDisplayName(event.target.value)}
                  placeholder="如何称呼你"
                  maxLength={32}
                  autoComplete="nickname"
                />
              </label>
            )}
            <div className="field">
              <label className="field__label" htmlFor="auth-username">
                用户名
              </label>
              <div className="field__control" ref={pickerRef}>
                <input
                  id="auth-username"
                  value={username}
                  onChange={(event) => setUsername(event.target.value)}
                  onKeyDown={(event) => {
                    if (event.key === 'Escape') {
                      setPickerOpen(false);
                    }
                  }}
                  placeholder="3-32 位字母、数字或下划线"
                  maxLength={32}
                  autoComplete="username"
                  autoFocus
                  required
                />
                {mode === 'login' && users.length > 0 && (
                  <button
                    type="button"
                    className="field__picker-toggle"
                    onClick={() => setPickerOpen((open) => !open)}
                    aria-label="选择已有账号"
                    aria-expanded={pickerOpen}
                    title="选择已有账号"
                  >
                    <ChevronDownIcon size={14} />
                  </button>
                )}
                {mode === 'login' && pickerOpen && users.length > 0 && (
                  <div className="field__picker">
                    {matchedUsers.length === 0 ? (
                      <p className="field__picker-empty">没有匹配的账号</p>
                    ) : (
                      matchedUsers.map((item) => (
                        <button
                          key={item.username}
                          type="button"
                          className="field__picker-item"
                          onClick={() => pickUser(item.username)}
                        >
                          <span className="avatar avatar--sm">
                            {initialOf(item.displayName || item.username)}
                          </span>
                          <span className="field__picker-names">
                            <span className="field__picker-name">
                              {item.displayName || item.username}
                            </span>
                            <span className="field__picker-handle">@{item.username}</span>
                          </span>
                        </button>
                      ))
                    )}
                  </div>
                )}
              </div>
            </div>
            <label className="field">
              <span className="field__label">密码</span>
              <input
                ref={passwordRef}
                type="password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                placeholder={mode === 'register' ? '至少 6 位字符' : '输入密码'}
                autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
                required
                minLength={6}
                maxLength={64}
              />
            </label>

            {error && <p className="auth-form__error">{error}</p>}

            <button type="submit" className="btn btn--primary auth-form__submit" disabled={busy}>
              {busy ? '请稍候…' : mode === 'login' ? '进入笔记本' : '注册并进入'}
            </button>
          </form>

          <footer className="auth-card__footer">
            <p>
              {mode === 'login' ? '还没有账号？' : '已经有账号了？'}
              <button
                type="button"
                className="auth-card__switch"
                onClick={() => switchMode(mode === 'login' ? 'register' : 'login')}
              >
                {mode === 'login' ? '立即注册' : '直接登录'}
              </button>
            </p>
            <p className="auth-card__note">本地部署 · 数据仅存储在你的设备上</p>
          </footer>
        </div>
      </section>
    </div>
  );
}
