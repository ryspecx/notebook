import { useState } from 'react';
import type { FormEvent } from 'react';
import { errorMessage } from '../api';
import { BookIcon, ExternalLinkIcon } from '../components/Icons';
import { useAuth } from '../context/authContext';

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

  const switchMode = (next: Mode) => {
    setMode(next);
    setError('');
  };

  const submit = async (event: FormEvent) => {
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
              数据存于本地 SQLite
            </li>
          </ul>
        </div>

        <div className="auth__hero-footer">
          <div className="auth__stamp" aria-hidden="true">
            <BookIcon size={16} />
            <span>私人物记</span>
          </div>
          <div className="auth__meta">
            <span>v0.0.1</span>
            <span>Robin.Young</span>
            <a href="https://github.com/ryspecx/notebook" target="_blank" rel="noreferrer">
              ryspecx/notebook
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
            <label className="field">
              <span className="field__label">用户名</span>
              <input
                value={username}
                onChange={(event) => setUsername(event.target.value)}
                placeholder="3-32 位字母、数字或下划线"
                maxLength={32}
                autoComplete="username"
                autoFocus
                required
              />
            </label>
            <label className="field">
              <span className="field__label">密码</span>
              <input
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
