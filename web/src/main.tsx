import React, { useCallback, useEffect, useRef, useState } from 'react';
import { createRoot } from 'react-dom/client';
import {
  Activity,
  ArrowDownToLine,
  ArrowLeft,
  ArrowRight,
  Check,
  CheckCircle2,
  ChevronRight,
  CircleHelp,
  Clipboard,
  Code2,
  Cpu,
  FileText,
  FolderOpen,
  KeyRound,
  Laptop,
  Loader2,
  LogOut,
  Monitor,
  Network,
  Pause,
  Play,
  Plus,
  RefreshCw,
  Search,
  Server,
  Settings2,
  ShieldCheck,
  Sparkles,
  Square,
  Terminal,
  Wifi,
  WifiOff,
  X,
} from 'lucide-react';
import '@fontsource-variable/manrope';
import './style.css';

type Device = {
  id: string;
  name: string;
  os: string;
  arch: string;
  transport: string;
  enabled: boolean;
  last_seen: string;
  cores: number;
  memory_gib: number;
  free_memory_gib: number;
  cpu_percent: number;
  gpus: { name: string; memory_mib: number }[];
  runtimes: string[];
  backends: string[];
  tags: string[];
  note?: string;
};
type Spec = {
  name: string;
  runtime: string;
  script: string;
  target: string;
  timeout_seconds: number;
  requirements: {
    os?: string;
    arch?: string;
    backend?: string;
    memory_gib?: number;
    tags?: string[];
  };
  output_paths: string[];
};
type Task = {
  id: string;
  spec: Spec;
  status: string;
  device_id?: string;
  created_at: string;
  started_at?: string;
  finished_at?: string;
  attempt: number;
  exit_code?: number;
  error?: string;
  cancel_requested: boolean;
  log_bytes: number;
  reason?: string;
  artifacts: { name: string; size: number; sha256: string }[];
};
type State = {
  version: string;
  devices: Device[];
  tasks: Task[];
  ai: { configured: boolean; model: string; base_url: string; mode: string };
  data_dir: string;
};
type Candidate = {
  device: Device;
  eligible: boolean;
  reasons: string[];
  busy: boolean;
  score: number;
};
type Plan = {
  id: string;
  summary: string;
  changes: string[];
  warnings: string[];
  task: Spec;
  model: string;
};
type Page = 'tasks' | 'devices' | 'ai' | 'settings' | 'compose' | 'detail';
const labels: Record<string, string> = {
  queued: '排队中',
  running: '执行中',
  unknown: '待确认',
  succeeded: '已完成',
  failed: '失败',
  cancelled: '已取消',
  interrupted: '已中断',
};
const terminal = (status: string) =>
  ['succeeded', 'failed', 'cancelled', 'interrupted'].includes(status);
const online = (d: Device) => Date.now() - new Date(d.last_seen).getTime() < 75000;
const date = (s?: string) =>
  s
    ? new Date(s).toLocaleString('zh-CN', {
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit',
        hour12: false,
      })
    : '—';
const duration = (t: Task) => {
  if (!t.started_at) return '等待分配';
  const sec = Math.max(
    0,
    Math.floor(
      ((t.finished_at ? new Date(t.finished_at).getTime() : Date.now()) -
        new Date(t.started_at).getTime()) /
        1000,
    ),
  );
  return sec < 60 ? `${sec} 秒` : `${Math.floor(sec / 60)} 分 ${sec % 60} 秒`;
};
const size = (n: number) =>
  n < 1024
    ? `${n} B`
    : n < 1024 ** 2
      ? `${(n / 1024).toFixed(1)} KB`
      : `${(n / 1024 ** 2).toFixed(1)} MB`;
const example = `import json\nimport platform\nimport time\nfrom pathlib import Path\n\nprint(f"执行设备：{platform.node()}", flush=True)\nresults = []\nfor step in range(1, 6):\n    value = sum(i * i for i in range(step * 10000))\n    results.append({"step": step, "value": value})\n    print(f"进度 {step}/5 · 结果 {value}", flush=True)\n    time.sleep(0.6)\n\nPath("result.json").write_text(\n    json.dumps({"device": platform.node(), "results": results},\n               ensure_ascii=False, indent=2), encoding="utf-8")\nprint("任务完成，结果已保存到 result.json", flush=True)\n`;
const initial: Spec = {
  name: '我的第一个计算任务',
  runtime: 'python',
  script: example,
  target: 'auto',
  timeout_seconds: 3600,
  requirements: { backend: 'cpu', memory_gib: 0 },
  output_paths: ['result.json'],
};
async function api<T = any>(path: string, method = 'GET', body?: unknown): Promise<T> {
  const r = await fetch('/api/' + path, {
    method,
    headers: body ? { 'Content-Type': 'application/json' } : undefined,
    body: body ? JSON.stringify(body) : undefined,
  });
  const data = await r.json();
  if (!r.ok) {
    if (r.status === 401) window.dispatchEvent(new Event('hub-unauthorized'));
    throw new Error(data.error || `请求失败 (${r.status})`);
  }
  return data;
}
function Brand() {
  return (
    <div className="brand">
      <span className="brandmark">
        <Network size={22} />
      </span>
      <span>
        DeviceHub<span className="brand-dot">.</span>
      </span>
    </div>
  );
}
function Badge({ status }: { status: string }) {
  return (
    <span className={`badge ${status}`}>
      <i />
      {labels[status] || status}
    </span>
  );
}
function App() {
  const [state, setState] = useState<State | null>(null),
    [authed, setAuthed] = useState<boolean | null>(null),
    [page, setPage] = useState<Page>('tasks'),
    [selected, setSelected] = useState(''),
    [draft, setDraft] = useState<Spec>(initial),
    [notice, setNotice] = useState(''),
    [connection, setConnection] = useState(true),
    [aiTask, setAiTask] = useState('');
  const refresh = useCallback(async () => {
    try {
      setState(await api<State>('state'));
      setAuthed(true);
      setConnection(true);
    } catch (e) {
      if (!(e instanceof Error && e.message.includes('登录'))) setConnection(false);
    }
  }, []);
  useEffect(() => {
    const un = () => setAuthed(false);
    window.addEventListener('hub-unauthorized', un);
    refresh();
    return () => window.removeEventListener('hub-unauthorized', un);
  }, [refresh]);
  useEffect(() => {
    if (!authed) return;
    const events = new EventSource('/api/events');
    let timer: ReturnType<typeof setTimeout>;
    events.onmessage = (e) => {
      if (e.data.startsWith('log:'))
        window.dispatchEvent(new CustomEvent('hub-log', { detail: e.data.slice(4) }));
      else {
        clearTimeout(timer);
        timer = setTimeout(refresh, 250);
      }
    };
    events.onopen = () => setConnection(true);
    events.onerror = () => setConnection(false);
    const fallback = setInterval(refresh, 15000);
    return () => {
      events.close();
      clearTimeout(timer);
      clearInterval(fallback);
    };
  }, [authed, refresh]);
  useEffect(() => {
    if (!notice) return;
    const timer = setTimeout(() => setNotice(''), 6500);
    return () => clearTimeout(timer);
  }, [notice]);
  const run = async (fn: () => Promise<void>) => {
    try {
      await fn();
      await refresh();
    } catch (e) {
      setNotice((e as Error).message);
    }
  };
  const open = (p: Page) => setPage(p);
  const showTask = (id: string) => {
    setSelected(id);
    setPage('detail');
  };
  if (authed === null)
    return (
      <div className="loading-page">
        <Brand />
        <Loader2 className="spin" />
        <p>正在连接你的设备中枢…</p>
      </div>
    );
  if (!authed) return <Login onLogin={refresh} />;
  if (!state)
    return (
      <div className="loading-page">
        <p>Hub 暂时不可达。</p>
        <button onClick={refresh}>重新连接</button>
      </div>
    );
  const active = state.tasks.filter((t) => t.status === 'running').length,
    waiting = state.tasks.filter((t) => t.status === 'queued').length,
    onlineCount = state.devices.filter(online).length;
  const navigation = [
    { id: 'tasks', icon: Activity, label: '任务', count: active + waiting },
    { id: 'devices', icon: Monitor, label: '设备', count: onlineCount },
    { id: 'ai', icon: Sparkles, label: 'AI 工作台' },
  ] as const;
  return (
    <div className="app-shell">
      <aside className="sidebar">
        <Brand />
        <div className="workspace-label">
          <span className="workspace-avatar">T</span>
          <div>
            <strong>个人工作空间</strong>
            <span>所有设备，一个入口</span>
          </div>
        </div>
        <nav aria-label="主导航">
          {navigation.map((n) => (
            <button
              key={n.id}
              className={`nav-item ${page === n.id || (n.id === 'tasks' && ['compose', 'detail'].includes(page)) ? 'active' : ''}`}
              aria-current={
                page === n.id || (n.id === 'tasks' && ['compose', 'detail'].includes(page))
                  ? 'page'
                  : undefined
              }
              onClick={() => open(n.id)}
            >
              <n.icon size={18} />
              <span>{n.label}</span>
              {'count' in n && <span className="nav-count">{n.count}</span>}
            </button>
          ))}
        </nav>
        <div className="sidebar-bottom">
          <div className="hub-health">
            <span className={`status-dot ${connection ? '' : 'off'}`} />
            <div>
              <strong>{connection ? 'Hub 已连接' : '正在重连 Hub'}</strong>
              <span>{state.version} · 本地工作空间</span>
            </div>
          </div>
          <button
            className={`nav-item ${page === 'settings' ? 'active' : ''}`}
            aria-current={page === 'settings' ? 'page' : undefined}
            onClick={() => open('settings')}
          >
            <Settings2 size={17} />
            设置与版本
          </button>
          <button
            className="nav-item subtle"
            onClick={() =>
              run(async () => {
                await api('logout', 'POST');
                setAuthed(false);
              })
            }
          >
            <LogOut size={17} />
            退出登录
          </button>
        </div>
      </aside>
      <div className="main-shell">
        <header className="topbar">
          <span>
            <FolderOpen size={15} />
            个人工作空间
            <ChevronRight size={14} />
            <strong>
              {
                (
                  {
                    tasks: '任务',
                    devices: '设备',
                    ai: 'AI 工作台',
                    settings: '设置与版本',
                    compose: '创建任务',
                    detail: '执行记录',
                  } as Record<Page, string>
                )[page]
              }
            </strong>
          </span>
          <span className="topbar-note">
            <ShieldCheck size={14} />
            私有设备中枢
          </span>
        </header>
        {!connection && (
          <div className="connection-banner">
            <WifiOff size={16} />与 Hub 的连接暂时中断，Worker 会保留任务与日志。
            <button onClick={refresh}>重新连接</button>
          </div>
        )}
        <main>
          {page === 'tasks' && (
            <TaskList
              state={state}
              onTask={showTask}
              onCreate={() => {
                setDraft({ ...initial });
                open('compose');
              }}
            />
          )}
          {page === 'compose' && (
            <Composer
              state={state}
              initialDraft={draft}
              onBack={() => open('tasks')}
              onSubmit={(s) =>
                run(async () => {
                  const t = await api<Task>('tasks', 'POST', s);
                  showTask(t.id);
                })
              }
              onError={setNotice}
            />
          )}
          {page === 'detail' && (
            <TaskDetail
              task={state.tasks.find((t) => t.id === selected)}
              state={state}
              onBack={() => open('tasks')}
              onAction={(id, action) =>
                run(async () => {
                  await api(`tasks/${id}/${action}`, 'POST');
                })
              }
              onAI={(id) => {
                setAiTask(id);
                open('ai');
              }}
            />
          )}
          {page === 'devices' && <Devices state={state} onError={setNotice} onChange={refresh} />}
          {page === 'ai' && (
            <AIWorkspace
              state={state}
              taskID={aiTask}
              clearTask={() => setAiTask('')}
              onUse={(s) => {
                setDraft(s);
                open('compose');
              }}
              onError={setNotice}
            />
          )}
          {page === 'settings' && <Settings state={state} />}
        </main>
        <footer className="page-footer">
          <span>DeviceHub v{state.version}</span>
          <span>任务有去处，结果有记录。</span>
        </footer>
      </div>
      {notice && (
        <div className="toast" role="alert">
          <CircleHelp size={18} />
          <span>{notice}</span>
          <button aria-label="关闭通知" onClick={() => setNotice('')}>
            <X size={16} />
          </button>
        </div>
      )}
    </div>
  );
}
function Login({ onLogin }: { onLogin: () => void }) {
  const [token, setToken] = useState(''),
    [error, setError] = useState(''),
    [busy, setBusy] = useState(false);
  return (
    <div className="login-page">
      <div className="login-panel">
        <Brand />
        <div className="login-symbol">
          <Network size={40} />
        </div>
        <h1>连接你的计算空间。</h1>
        <p>从这里提交任务，让合适的设备开始工作。</p>
        <form
          onSubmit={async (e) => {
            e.preventDefault();
            setBusy(true);
            setError('');
            try {
              await api('login', 'POST', { token });
              onLogin();
            } catch (e) {
              setError((e as Error).message);
            } finally {
              setBusy(false);
            }
          }}
        >
          <label htmlFor="access-token">访问令牌</label>
          <input
            id="access-token"
            type="password"
            value={token}
            onChange={(e) => setToken(e.target.value)}
            placeholder="粘贴 Hub 的访问令牌"
            autoComplete="current-password"
            required
            autoFocus
          />
          {error && (
            <p className="field-error" role="alert">
              {error}
            </p>
          )}
          <button className="button primary wide" disabled={busy}>
            {busy ? <Loader2 className="spin" size={17} /> : <KeyRound size={17} />}进入工作空间
            <ArrowRight size={17} />
          </button>
        </form>
        <div className="login-help">
          <ShieldCheck size={17} />
          <p>
            首次使用：在运行 Hub 的主机上读取 <code>data/hub/admin.token</code>
            ，或使用启动脚本显示令牌。
          </p>
        </div>
      </div>
      <div className="login-art" aria-hidden="true">
        <div className="orbit o1" />
        <div className="orbit o2" />
        <div className="art-center">
          <Network size={46} />
        </div>
        <span className="art-device ad1">
          <Laptop size={29} />
        </span>
        <span className="art-device ad2">
          <Server size={29} />
        </span>
        <span className="art-device ad3">
          <Monitor size={29} />
        </span>
        <p>不同设备。共同完成。</p>
      </div>
    </div>
  );
}
function TaskList({
  state,
  onTask,
  onCreate,
}: {
  state: State;
  onTask: (id: string) => void;
  onCreate: () => void;
}) {
  const [filter, setFilter] = useState('all'),
    [query, setQuery] = useState('');
  const tasks = state.tasks.filter(
    (t) =>
      (filter === 'all' ||
        (filter === 'active'
          ? ['queued', 'running', 'unknown'].includes(t.status)
          : t.status === filter)) &&
      (t.spec.name + ' ' + t.id).toLowerCase().includes(query.toLowerCase()),
  );
  return (
    <div className="page">
      <div className="page-heading">
        <div>
          <h1>让任务找到合适的设备。</h1>
          <p>分配、执行与结果，都在同一个工作空间。</p>
        </div>
        <button className="button primary" onClick={onCreate}>
          <Plus size={18} />
          创建任务
        </button>
      </div>
      <div className="workspace-grid">
        <section className="task-area">
          <div className="section-top">
            <div className="tabs" aria-label="任务筛选">
              {[
                ['all', '全部任务'],
                ['active', '进行中'],
                ['succeeded', '已完成'],
                ['failed', '失败'],
              ].map(([v, l]) => (
                <button
                  key={v}
                  className={filter === v ? 'selected' : ''}
                  aria-pressed={filter === v}
                  onClick={() => setFilter(v)}
                >
                  {l}
                  {v === 'all' && <span>{state.tasks.length}</span>}
                </button>
              ))}
            </div>
            <label className="search">
              <Search size={16} />
              <input
                aria-label="搜索任务"
                placeholder="搜索任务"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
              />
            </label>
          </div>
          {tasks.length === 0 ? (
            <div className="empty-state">
              <div className="empty-icon">
                <Activity size={28} />
              </div>
              <h2>{state.tasks.length ? '没有匹配的任务' : '第一个任务，从这里开始。'}</h2>
              <p>
                {state.tasks.length
                  ? '调整筛选条件，或者创建一个新任务。'
                  : '提交 Python 或 Shell 脚本，查看真实日志并收集结果。'}
              </p>
              <button className="button secondary" onClick={onCreate}>
                {state.tasks.length ? '创建任务' : '试运行一个 Python 示例'}
                <ArrowRight size={16} />
              </button>
              {!state.tasks.length && (
                <div className="example-preview">
                  <span className="code-dot" />
                  <code>python · 独立执行 · 实时日志 · result.json</code>
                </div>
              )}
            </div>
          ) : (
            <div className="task-table">
              <div className="table-head">
                <span>任务 / 运行环境</span>
                <span>状态</span>
                <span>执行设备</span>
                <span>创建时间</span>
                <span />
              </div>
              {tasks.map((t) => (
                <button className="task-row" key={t.id} onClick={() => onTask(t.id)}>
                  <div className="task-name">
                    <span className={`runtime-icon ${t.spec.runtime}`}>
                      <Code2 size={18} />
                    </span>
                    <div>
                      <strong>{t.spec.name}</strong>
                      <span>
                        {t.spec.runtime === 'python' ? 'Python' : 'Shell'}
                        <i>·</i>
                        {t.spec.requirements.backend?.toUpperCase() || 'CPU'}
                        <i>·</i>
                        {t.attempt ? `第 ${t.attempt} 次执行` : '尚未执行'}
                      </span>
                    </div>
                  </div>
                  <Badge status={t.status} />
                  <span className="cell-device">
                    {state.devices.find((d) => d.id === t.device_id)?.name || '等待分配'}
                  </span>
                  <span className="cell-date">{date(t.created_at)}</span>
                  <ChevronRight size={16} />
                </button>
              ))}
            </div>
          )}
          <div className="queue-foot">
            <ShieldCheck size={15} />
            任务与执行记录持久保存。关闭此页面后，Worker 继续运行。
          </div>
        </section>
        <aside className="device-rail">
          <div className="rail-heading">
            <h2>计算设备</h2>
            <span>
              {state.devices.filter(online).length} 在线 / {state.devices.length}
            </span>
          </div>
          {state.devices.length === 0 ? (
            <p className="muted">还没有接入设备。打开设备页，连接第一个 Worker。</p>
          ) : (
            state.devices.map((d) => (
              <div className="rail-device" key={d.id}>
                <div className="device-icon">
                  <Monitor size={20} />
                  <i className={online(d) ? 'online' : ''} />
                </div>
                <div>
                  <strong>{d.name}</strong>
                  <span>
                    {d.os} · {d.arch}
                  </span>
                  <small>
                    {!d.enabled
                      ? '已暂停接收'
                      : online(d)
                        ? `${d.cores || '—'} 核 · ${d.free_memory_gib.toFixed(1)} GB 可用`
                        : '等待连接'}
                  </small>
                </div>
              </div>
            ))
          )}
          <div className="rail-divider" />
          <div className="rail-note">
            <Network size={19} />
            <h3>按能力分配任务</h3>
            <p>先匹配运行环境与资源条件，再选择可用设备。设备忙碌时，任务留在队列。</p>
          </div>
          <div className="roadmap-note">
            <span>后续迭代</span>
            <p>iPad 原生计算、跨架构验证与屏幕控制。</p>
          </div>
        </aside>
      </div>
    </div>
  );
}
function Composer({
  state,
  initialDraft,
  onBack,
  onSubmit,
  onError,
}: {
  state: State;
  initialDraft: Spec;
  onBack: () => void;
  onSubmit: (s: Spec) => void;
  onError: (s: string) => void;
}) {
  const [spec, setSpec] = useState<Spec>(() => structuredClone(initialDraft)),
    [candidates, setCandidates] = useState<Candidate[]>([]),
    [candidateKey, setCandidateKey] = useState(''),
    [checking, setChecking] = useState(true),
    [compatibilityError, setCompatibilityError] = useState(''),
    [probeNonce, setProbeNonce] = useState(0),
    [busy, setBusy] = useState(false);
  const specKey = JSON.stringify(spec);
  const update = (key: keyof Spec, value: any) => setSpec((s) => ({ ...s, [key]: value }));
  useEffect(() => {
    let alive = true;
    setChecking(true);
    setCandidates([]);
    setCompatibilityError('');
    const timer = setTimeout(() => {
      api<Candidate[]>('candidates', 'POST', spec)
        .then((v) => {
          if (alive) {
            setCandidates(v);
            setCandidateKey(specKey);
          }
        })
        .catch((error) => {
          if (alive) setCompatibilityError((error as Error).message);
        })
        .finally(() => {
          if (alive) setChecking(false);
        });
    }, 350);
    return () => {
      alive = false;
      clearTimeout(timer);
    };
  }, [spec, probeNonce]);
  return (
    <div className="page">
      <button className="back-link" onClick={onBack}>
        <ArrowLeft size={16} />
        返回任务
      </button>
      <div className="page-heading">
        <div>
          <h1>创建一个任务</h1>
          <p>定义要做什么，再决定在哪里执行。</p>
        </div>
      </div>
      <form
        onSubmit={async (e) => {
          e.preventDefault();
          setBusy(true);
          try {
            await onSubmit(spec);
          } catch (e) {
            onError((e as Error).message);
          } finally {
            setBusy(false);
          }
        }}
      >
        <div className="compose-grid">
          <section className="panel editor-panel">
            <div className="form-row">
              <label>
                任务名称
                <input
                  value={spec.name}
                  onChange={(e) => update('name', e.target.value)}
                  required
                  maxLength={100}
                />
              </label>
              <label className="runtime-select">
                运行环境
                <select value={spec.runtime} onChange={(e) => update('runtime', e.target.value)}>
                  <option value="python">Python</option>
                  <option value="shell">Shell（Windows 使用 PowerShell）</option>
                </select>
              </label>
            </div>
            <div className="editor-toolbar">
              <span>
                <Terminal size={16} />
                执行脚本
              </span>
              <button
                type="button"
                className="text-button"
                onClick={() => setSpec(structuredClone(initial))}
              >
                载入 Python 示例
              </button>
            </div>
            <textarea
              className="code-editor"
              spellCheck={false}
              aria-label="执行脚本"
              value={spec.script}
              onChange={(e) => update('script', e.target.value)}
              required
            />
            <div className="editor-footer">
              <span>UTF-8</span>
              <span>{spec.script.split('\n').length} 行</span>
              <span>每次执行使用独立目录</span>
            </div>
            <label className="output-field">
              收集结果文件
              <input
                value={spec.output_paths.join(', ')}
                onChange={(e) =>
                  update(
                    'output_paths',
                    e.target.value
                      .split(',')
                      .map((s) => s.trim())
                      .filter(Boolean),
                  )
                }
                placeholder="result.json, outputs/*.csv"
              />
              <small>填写相对路径，逗号分隔；每个文件最大 32 MB。SSH 任务请留空。</small>
            </label>
          </section>
          <aside className="assignment-panel panel">
            <div className="panel-title">
              <Cpu size={18} />
              <h2>执行分配</h2>
            </div>
            <label>
              目标设备
              <select value={spec.target} onChange={(e) => update('target', e.target.value)}>
                <option value="auto">自动选择兼容设备</option>
                {state.devices.map((d) => (
                  <option key={d.id} value={d.id}>
                    {d.name}
                    {online(d) ? '' : '（离线）'}
                  </option>
                ))}
              </select>
            </label>
            <div className="form-row">
              <label>
                计算后端
                <select
                  value={spec.requirements.backend || 'cpu'}
                  onChange={(e) =>
                    update('requirements', { ...spec.requirements, backend: e.target.value })
                  }
                >
                  <option value="cpu">CPU</option>
                  <option value="cuda">CUDA</option>
                  <option value="mps">MPS（需验证能力）</option>
                </select>
              </label>
              <label>
                最低可用内存 / GB
                <input
                  type="number"
                  min="0"
                  step="0.5"
                  value={spec.requirements.memory_gib || 0}
                  onChange={(e) =>
                    update('requirements', {
                      ...spec.requirements,
                      memory_gib: Number(e.target.value),
                    })
                  }
                />
              </label>
            </div>
            <label>
              最长运行时间 / 秒
              <input
                type="number"
                min="1"
                max="604800"
                value={spec.timeout_seconds}
                onChange={(e) => update('timeout_seconds', Number(e.target.value))}
                required
              />
            </label>
            <div className="compatibility" aria-live="polite" aria-busy={checking}>
              <h3>
                <ShieldCheck size={15} />
                兼容性预览
              </h3>
              {checking ? (
                <p>正在核对当前任务的设备条件…</p>
              ) : compatibilityError ? (
                <div>
                  <p className="field-error">无法更新匹配结果：{compatibilityError}</p>
                  <button
                    type="button"
                    className="text-button"
                    onClick={() => setProbeNonce((v) => v + 1)}
                  >
                    重新检查
                  </button>
                  <p className="form-note">仍可提交到队列，调度器会重新核对实际条件。</p>
                </div>
              ) : candidates.length === 0 || candidateKey !== specKey ? (
                <p>接入 Worker 后，这里会显示匹配结果。任务可先进入队列。</p>
              ) : (
                candidates.map((c) => (
                  <div className="candidate" key={c.device.id}>
                    <div>
                      <span className={`status-dot ${c.eligible ? '' : 'off'}`} />
                      <strong>{c.device.name}</strong>
                      {c.eligible && <Check size={14} />}
                    </div>
                    <p>{c.reasons.join('；')}</p>
                  </div>
                ))
              )}
            </div>
            <button
              className="button primary wide"
              disabled={busy || !spec.name.trim() || !spec.script.trim()}
            >
              {busy ? <Loader2 className="spin" size={16} /> : <Play size={16} />}提交执行
            </button>
            <p className="form-note">系统根据实际能力分配。没有匹配设备时，任务保持排队。</p>
          </aside>
        </div>
      </form>
    </div>
  );
}
function TaskDetail({
  task: t,
  state,
  onBack,
  onAction,
  onAI,
}: {
  task?: Task;
  state: State;
  onBack: () => void;
  onAction: (id: string, action: string) => void;
  onAI: (id: string) => void;
}) {
  const [tab, setTab] = useState('logs'),
    [text, setText] = useState(''),
    [attempt, setAttempt] = useState(0),
    [error, setError] = useState('');
  const cursor = useRef(0),
    locked = useRef(false),
    generation = useRef(0),
    pre = useRef<HTMLPreElement>(null);
  const id = t?.id;
  const chosenAttempt = attempt || t?.attempt || 0;
  useEffect(() => {
    setAttempt(0);
    setTab('logs');
  }, [id]);
  useEffect(() => {
    generation.current++;
    const gen = generation.current;
    cursor.current = 0;
    locked.current = false;
    setText('');
    setError('');
    if (!t || !chosenAttempt) return;
    const load = async () => {
      if (locked.current) return;
      locked.current = true;
      try {
        let more = true;
        while (more) {
          const r = await api<{ text: string; next: number; truncated: boolean }>(
            `tasks/${t.id}/logs?offset=${cursor.current}&attempt=${chosenAttempt}`,
          );
          if (gen !== generation.current) return;
          more = r.text.length >= 128 * 1024 && r.next > cursor.current;
          cursor.current = r.next;
          setText((v) => v + r.text);
          if (r.truncated) setError('已同步前 16 MB 日志；Worker 本地日志最多保留 64 MB。');
        }
      } catch (e) {
        if (gen === generation.current) setError((e as Error).message);
      } finally {
        if (gen === generation.current) locked.current = false;
      }
    };
    load();
    const listener = (e: Event) => {
      if ((e as CustomEvent).detail === t.id) load();
    };
    window.addEventListener('hub-log', listener);
    const timer = setInterval(load, 15000);
    return () => {
      generation.current++;
      window.removeEventListener('hub-log', listener);
      clearInterval(timer);
    };
  }, [id, chosenAttempt]);
  useEffect(() => {
    if (pre.current) pre.current.scrollTop = pre.current.scrollHeight;
  }, [text]);
  if (!t)
    return (
      <div className="page">
        <button className="back-link" onClick={onBack}>
          <ArrowLeft size={16} />
          返回任务
        </button>
        <p>任务记录暂时不可用。</p>
      </div>
    );
  const d = state.devices.find((v) => v.id === t.device_id);
  return (
    <div className="page">
      <button className="back-link" onClick={onBack}>
        <ArrowLeft size={16} />
        返回任务
      </button>
      <div className="page-heading task-detail-heading">
        <div>
          <div className="title-with-status">
            <h1>{t.spec.name}</h1>
            <Badge status={t.status} />
          </div>
          <p>
            <code>{t.id}</code>
            <span className="separator">/</span>创建于 {date(t.created_at)}
          </p>
        </div>
        <div className="button-group">
          <button className="button secondary" onClick={() => onAI(t.id)}>
            <Sparkles size={16} />
            AI 分析
          </button>
          {terminal(t.status) ? (
            <button className="button secondary" onClick={() => onAction(t.id, 'retry')}>
              <RefreshCw size={16} />
              重新执行
            </button>
          ) : (
            <button
              className="button danger"
              disabled={t.cancel_requested}
              onClick={() => onAction(t.id, 'cancel')}
            >
              <Square size={14} />
              {t.cancel_requested ? '等待 Worker 取消' : '取消任务'}
            </button>
          )}
        </div>
      </div>
      {t.error && (
        <div className={`task-alert ${t.status === 'unknown' ? 'warning' : ''}`}>
          <CircleHelp size={17} />
          <span>{t.error}</span>
        </div>
      )}
      <div className="execution-strip">
        <div>
          <span>执行设备</span>
          <strong>
            <Monitor size={16} />
            {d?.name || '等待分配'}
          </strong>
        </div>
        <div>
          <span>运行环境</span>
          <strong>
            {t.spec.runtime} · {t.spec.requirements.backend?.toUpperCase()}
          </strong>
        </div>
        <div>
          <span>执行时长</span>
          <strong>{duration(t)}</strong>
        </div>
        <div>
          <span>退出状态</span>
          <strong>{t.exit_code === undefined ? '—' : t.exit_code}</strong>
        </div>
      </div>
      <section className="panel execution-panel">
        <div className="section-top">
          <div className="tabs">
            {[
              ['logs', '执行日志'],
              ['artifacts', `结果文件 (${t.artifacts.length})`],
              ['script', '任务脚本'],
            ].map(([v, l]) => (
              <button
                key={v}
                className={tab === v ? 'selected' : ''}
                aria-pressed={tab === v}
                onClick={() => setTab(v)}
              >
                {l}
              </button>
            ))}
          </div>
          <label className="attempt-select">
            执行记录
            <select
              aria-label="选择执行次数"
              value={chosenAttempt}
              onChange={(e) => setAttempt(Number(e.target.value))}
            >
              {t.attempt === 0 ? (
                <option value={0}>尚未执行</option>
              ) : (
                Array.from({ length: t.attempt }, (_, i) => i + 1).map((n) => (
                  <option key={n} value={n}>
                    第 {n} 次
                  </option>
                ))
              )}
            </select>
          </label>
        </div>
        {tab === 'logs' && (
          <>
            <div className="console-top">
              <span className={`status-dot ${t.status === 'running' ? '' : 'off'}`} />
              <span>{t.status === 'running' ? '实时输出' : labels[t.status]}</span>
              <span className="console-size">{size(t.log_bytes)}</span>
              <button
                className="icon-button"
                aria-label="复制日志"
                onClick={() => navigator.clipboard?.writeText(text)}
              >
                <Clipboard size={15} />
              </button>
            </div>
            <pre className="console" ref={pre} aria-label="执行日志">
              {text || (
                <span className="console-empty">
                  {t.status === 'queued' ? '任务正在等待兼容设备。' : '等待任务输出…'}
                </span>
              )}
            </pre>
            {error && <p className="field-error log-error">{error}</p>}
          </>
        )}
        {tab === 'script' && <pre className="script-view">{t.spec.script}</pre>}
        {tab === 'artifacts' &&
          (t.artifacts.length ? (
            <div className="artifact-list">
              {t.artifacts.map((a) => (
                <a
                  className="artifact-row"
                  key={a.name}
                  href={`/api/tasks/${t.id}/artifact?name=${encodeURIComponent(a.name)}`}
                >
                  <FileText size={22} />
                  <div>
                    <strong>{a.name}</strong>
                    <span>
                      {size(a.size)} · SHA-256 {a.sha256.slice(0, 16)}…
                    </span>
                  </div>
                  <ArrowDownToLine size={18} />
                </a>
              ))}
            </div>
          ) : (
            <div className="empty-state compact">
              <FolderOpen size={28} />
              <h2>还没有结果文件</h2>
              <p>成功执行后，Worker 会上传任务声明的输出文件。</p>
            </div>
          ))}
      </section>
      {t.reason && (
        <p className="assignment-reason">
          <ShieldCheck size={16} />
          {t.reason}
        </p>
      )}
      <p className="form-note">
        历史次数切换用于查看日志；结果文件展示最新一次执行。重新执行会保留先前日志，并生成新的执行次数。
      </p>
    </div>
  );
}
function Devices({
  state,
  onError,
  onChange,
}: {
  state: State;
  onError: (s: string) => void;
  onChange: () => void;
}) {
  const [adding, setAdding] = useState(false),
    [kind, setKind] = useState('agent'),
    [enrollment, setEnrollment] = useState(''),
    [expiry, setExpiry] = useState(''),
    [busy, setBusy] = useState(false),
    [ssh, setSSH] = useState({ name: '', host: '', user: '', port: 22, python: 'python3' });
  const action = async (fn: () => Promise<void>) => {
    setBusy(true);
    try {
      await fn();
      onChange();
    } catch (e) {
      onError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="page">
      <div className="page-heading">
        <div>
          <h1>把设备连接起来。</h1>
          <p>每个执行节点声明能力，任务按实际条件分配。</p>
        </div>
        <button className="button primary" onClick={() => setAdding((v) => !v)}>
          {adding ? <X size={17} /> : <Plus size={17} />} {adding ? '收起接入' : '接入设备'}
        </button>
      </div>
      {adding && (
        <section className="panel enrollment-panel">
          <div className="tabs">
            <button
              className={kind === 'agent' ? 'selected' : ''}
              aria-pressed={kind === 'agent'}
              onClick={() => setKind('agent')}
            >
              独立 Worker
            </button>
            <button
              className={kind === 'ssh' ? 'selected' : ''}
              aria-pressed={kind === 'ssh'}
              onClick={() => setKind('ssh')}
            >
              已有 SSH 设备
            </button>
          </div>
          {kind === 'agent' ? (
            <div className="enrollment-content">
              <div>
                <h2>让另一台电脑贡献算力</h2>
                <p>复制对应平台的 Worker 程序，在目标设备使用一次性接入令牌完成注册。</p>
                <button
                  className="button secondary"
                  disabled={busy}
                  onClick={() =>
                    action(async () => {
                      const r = await api('enrollments', 'POST');
                      setEnrollment(r.token);
                      setExpiry(r.expires);
                    })
                  }
                >
                  <KeyRound size={16} />
                  {enrollment ? '重新生成接入令牌' : '生成接入令牌'}
                </button>
              </div>
              <div className="enrollment-code">
                {enrollment ? (
                  <>
                    <label>
                      接入令牌（有效期至 {date(expiry)}）
                      <input
                        readOnly
                        value={enrollment}
                        aria-label="接入令牌"
                        onFocus={(e) => e.target.select()}
                      />
                    </label>
                    <p>
                      在目标设备设置 <code>DEVICEHUB_ENROLLMENT_TOKEN</code>，运行：
                    </p>
                    <pre>devicehub worker --hub https://你的Hub地址 --name 我的设备</pre>
                    <small>接入令牌只能使用一次。详细命令见项目 docs/QUICKSTART.md。</small>
                  </>
                ) : (
                  <div className="token-empty">
                    <KeyRound size={24} />
                    <p>生成令牌后显示连接说明。</p>
                  </div>
                )}
              </div>
            </div>
          ) : (
            <form
              className="ssh-form"
              onSubmit={(e) => {
                e.preventDefault();
                action(async () => {
                  await api('devices/ssh', 'POST', {
                    name: ssh.name,
                    ssh: { host: ssh.host, user: ssh.user, port: ssh.port, python: ssh.python },
                  });
                  setAdding(false);
                });
              }}
            >
              <p>
                复用运行 Hub 的主机上已有的 SSH 密钥与别名。支持 POSIX
                远端；保留严格的主机密钥校验。
              </p>
              <div className="form-row">
                <label>
                  设备名称
                  <input
                    value={ssh.name}
                    onChange={(e) => setSSH({ ...ssh, name: e.target.value })}
                    placeholder="例如：实验计算机"
                    required
                  />
                </label>
                <label>
                  SSH 主机或别名
                  <input
                    value={ssh.host}
                    onChange={(e) => setSSH({ ...ssh, host: e.target.value })}
                    placeholder="已有 SSH alias / hostname"
                    required
                  />
                </label>
              </div>
              <div className="form-row">
                <label>
                  用户名（可选）
                  <input
                    value={ssh.user}
                    onChange={(e) => setSSH({ ...ssh, user: e.target.value })}
                  />
                </label>
                <label>
                  端口
                  <input
                    type="number"
                    min="1"
                    max="65535"
                    value={ssh.port}
                    onChange={(e) => setSSH({ ...ssh, port: Number(e.target.value) })}
                  />
                </label>
                <label>
                  Python 命令
                  <input
                    value={ssh.python}
                    onChange={(e) => setSSH({ ...ssh, python: e.target.value })}
                  />
                </label>
              </div>
              <button className="button primary" disabled={busy}>
                <Plus size={16} />
                添加 SSH 设备
              </button>
              <small>
                添加后点击“测试连接”，成功后可提交任务。v0.1 SSH 收集执行日志，结果文件请通过 Worker
                收集。
              </small>
            </form>
          )}
        </section>
      )}
      <section className="device-list panel">
        {state.devices.length === 0 ? (
          <div className="empty-state">
            <Network size={30} />
            <h2>接入第一台设备</h2>
            <p>启动本机 Worker，或通过接入令牌连接另一台电脑。</p>
          </div>
        ) : (
          state.devices.map((d) => (
            <div className="device-row" key={d.id}>
              <span className="device-large-icon">
                {d.transport === 'ssh' ? <Server size={24} /> : <Monitor size={24} />}
              </span>
              <div className="device-main">
                <div>
                  <h2>{d.name}</h2>
                  <span className={`connection-state ${online(d) ? 'is-online' : ''}`}>
                    <i />
                    {online(d) ? '在线' : '离线'}
                  </span>
                  {!d.enabled && <span className="paused-label">暂停接收</span>}
                </div>
                <p>
                  {d.os || '待探测'} / {d.arch || '待探测'}
                  <span>·</span>
                  {d.transport === 'ssh' ? 'SSH' : '独立 Worker'}
                  <span>·</span>
                  {d.id === 'local' ? '本机' : d.id}
                </p>
                <div className="capability-tags">
                  {d.runtimes?.map((r) => (
                    <span key={r}>{r}</span>
                  ))}
                  {d.backends?.map((b) => (
                    <span key={b}>{b.toUpperCase()}</span>
                  ))}
                  {d.gpus?.map((g) => (
                    <span key={g.name}>{g.name}</span>
                  ))}
                </div>
                {d.note && <p className="device-note">{d.note}</p>}
              </div>
              <div className="device-resource">
                <strong>
                  {d.cores || '—'}
                  <small> 核</small>
                </strong>
                <span>
                  {d.free_memory_gib.toFixed(1)} / {d.memory_gib.toFixed(1)} GB 可用
                </span>
              </div>
              <div className="device-actions">
                {d.transport === 'ssh' && (
                  <button
                    className="button secondary small"
                    disabled={busy}
                    onClick={() =>
                      action(async () => {
                        const r = await api(`devices/${d.id}/probe`, 'POST');
                        if (!r.ok) throw new Error(r.message);
                      })
                    }
                  >
                    <Wifi size={14} />
                    测试连接
                  </button>
                )}
                <button
                  className="button secondary small"
                  disabled={busy}
                  onClick={() =>
                    action(async () => {
                      await api(`devices/${d.id}`, 'PATCH', {
                        name: d.name,
                        enabled: !d.enabled,
                        tags: d.tags || [],
                      });
                    })
                  }
                >
                  {d.enabled ? <Pause size={14} /> : <Play size={14} />}{' '}
                  {d.enabled ? '暂停接收' : '恢复接收'}
                </button>
              </div>
            </div>
          ))
        )}
      </section>
      <div className="platform-note">
        <Laptop size={22} />
        <div>
          <h3>桌面 Worker 已提供跨平台构建路径</h3>
          <p>
            Windows、Linux、macOS 使用各自的程序。iPad
            原生执行器将在后续迭代接入；浏览器现在即可用作控制端。
          </p>
        </div>
      </div>
    </div>
  );
}
function AIWorkspace({
  state,
  taskID,
  clearTask,
  onUse,
  onError,
}: {
  state: State;
  taskID: string;
  clearTask: () => void;
  onUse: (s: Spec) => void;
  onError: (s: string) => void;
}) {
  const [prompt, setPrompt] = useState(''),
    [script, setScript] = useState(''),
    [consent, setConsent] = useState(false),
    [busy, setBusy] = useState(false),
    [plan, setPlan] = useState<Plan | null>(null);
  const task = state.tasks.find((t) => t.id === taskID);
  return (
    <div className="page">
      <div className="page-heading">
        <div>
          <h1>从目标，到执行计划。</h1>
          <p>让 AI 协助理解任务、检查兼容性与分析错误。</p>
        </div>
        <span className={`ai-status ${state.ai.configured ? 'ready' : ''}`}>
          <span className={`status-dot ${state.ai.configured ? '' : 'off'}`} />
          {state.ai.configured ? state.ai.model : 'AI 尚未配置'}
        </span>
      </div>
      <div className="ai-grid">
        <section className="panel ai-input">
          <div className="panel-title">
            <Sparkles size={20} />
            <h2>{task ? '分析一次实际执行' : '描述你想完成的任务'}</h2>
          </div>
          {task && (
            <div className="selected-task">
              <span>
                <FileText size={16} />
                {task.spec.name}
              </span>
              <button className="icon-button" aria-label="清除所选任务" onClick={clearTask}>
                <X size={16} />
              </button>
            </div>
          )}
          <label>
            任务目标
            <textarea
              rows={5}
              value={prompt}
              onChange={(e) => setPrompt(e.target.value)}
              placeholder={
                task
                  ? '解释失败原因，给出保持原有计算逻辑的修复方案。'
                  : '例如：创建一个 Python 小实验，分配给兼容的空闲设备，输出进度并保存 result.json。'
              }
            />
          </label>
          {!task && (
            <label>
              参考脚本（可选）
              <textarea
                className="reference-code"
                rows={8}
                spellCheck={false}
                value={script}
                onChange={(e) => setScript(e.target.value)}
                placeholder="粘贴需要分析或适配的代码"
              />
            </label>
          )}
          <label className="checkbox-label">
            <input
              type="checkbox"
              checked={consent}
              onChange={(e) => setConsent(e.target.checked)}
            />
            <span>
              将本次描述、{task ? '所选脚本与末尾日志' : '参考脚本'}
              及设备能力摘要发送到已配置的模型服务。
            </span>
          </label>
          <button
            className="button primary wide"
            disabled={busy || !consent || !state.ai.configured || prompt.trim().length < 2}
            onClick={async () => {
              setBusy(true);
              setPlan(null);
              try {
                setPlan(
                  await api<Plan>('ai/plan', 'POST', {
                    prompt,
                    script,
                    runtime: 'python',
                    consent,
                    task_id: taskID || undefined,
                  }),
                );
              } catch (e) {
                onError((e as Error).message);
              } finally {
                setBusy(false);
              }
            }}
          >
            {busy ? <Loader2 size={17} className="spin" /> : <Sparkles size={17} />}{' '}
            {busy ? '正在分析，最长等待 90 秒…' : '生成候选计划'}
          </button>
          {!state.ai.configured && (
            <p className="config-note">
              在 Hub 主机设置模型接口、模型名与密钥后重启。配置方法见“设置与版本”。
            </p>
          )}
        </section>
        <section className="panel ai-output">
          {plan ? (
            <>
              <div className="panel-title">
                <CheckCircle2 size={19} />
                <h2>候选计划</h2>
              </div>
              <p className="plan-summary">{plan.summary}</p>
              {plan.changes.length > 0 && (
                <div className="plan-notes">
                  <h3>计划变更</h3>
                  {plan.changes.map((v, i) => (
                    <p key={i}>
                      <Check size={14} />
                      {v}
                    </p>
                  ))}
                </div>
              )}
              {plan.warnings.length > 0 && (
                <div className="plan-warnings">
                  <h3>执行前需要了解</h3>
                  {plan.warnings.map((v, i) => (
                    <p key={i}>{v}</p>
                  ))}
                </div>
              )}
              <div className="plan-meta">
                <span>
                  {plan.task.runtime} / {plan.task.requirements.backend}
                </span>
                <span>{plan.model}</span>
              </div>
              <pre className="plan-script">{plan.task.script}</pre>
              <button className="button primary" onClick={() => onUse(plan.task)}>
                审阅并创建任务
                <ArrowRight size={16} />
              </button>
              <p className="form-note">生成计划尚未执行。进入创建页后可修改脚本并检查设备匹配。</p>
            </>
          ) : (
            <div className="ai-placeholder">
              <div className="empty-icon">
                <Sparkles size={28} />
              </div>
              <h2>{busy ? '正在组织执行方案' : '计划会在这里展开。'}</h2>
              <p>查看建议、脚本与限制，再决定如何执行。</p>
              <div className="ai-principles">
                <span>
                  <ShieldCheck size={16} />
                  能力匹配
                </span>
                <span>
                  <Code2 size={16} />
                  保留计算语义
                </span>
                <span>
                  <FileText size={16} />
                  记录生成版本
                </span>
              </div>
            </div>
          )}
        </section>
      </div>
    </div>
  );
}
function Settings({ state }: { state: State }) {
  return (
    <div className="page settings-page">
      <div className="page-heading">
        <div>
          <h1>工作空间设置</h1>
          <p>运行位置、模型接入与版本边界。</p>
        </div>
      </div>
      <section className="panel settings-section">
        <div className="panel-title">
          <Server size={18} />
          <h2>当前运行</h2>
        </div>
        <dl>
          <div>
            <dt>版本</dt>
            <dd>v{state.version}</dd>
          </div>
          <div>
            <dt>数据位置</dt>
            <dd>
              <code>{state.data_dir}</code>
            </dd>
          </div>
          <div>
            <dt>执行机制</dt>
            <dd>独立 Worker，单设备串行；Hub 持久保存队列与日志</dd>
          </div>
          <div>
            <dt>访问方式</dt>
            <dd>单用户令牌登录；默认仅监听本机</dd>
          </div>
        </dl>
      </section>
      <section className="panel settings-section">
        <div className="panel-title">
          <Sparkles size={18} />
          <h2>AI 接口</h2>
          <span className="settings-value">{state.ai.configured ? '已配置' : '等待配置'}</span>
        </div>
        <p>在启动 Hub 的 PowerShell 会话设置以下环境变量。密钥只由服务端读取。</p>
        <pre className="config-code">{`$env:DEVICEHUB_AI_API_KEY = '<你的密钥>'\n$env:DEVICEHUB_AI_MODEL = '<你的可用模型名>'\n$env:DEVICEHUB_AI_BASE_URL = 'https://api.openai.com/v1'\n$env:DEVICEHUB_AI_MODE = 'responses'\n./scripts/Start.ps1`}</pre>
        <p>
          兼容的其他服务可使用 <code>chat</code> 模式；需支持结构化输出。当前服务：
          <code>{state.ai.base_url}</code>
        </p>
      </section>
      <section className="panel settings-section">
        <div className="panel-title">
          <FileText size={18} />
          <h2>迭代记录</h2>
        </div>
        <dl>
          <div>
            <dt>已实现</dt>
            <dd>真实任务执行、设备接入、能力匹配、日志、取消、结果文件与可选 AI 规划</dd>
          </div>
          <div>
            <dt>后续迭代</dt>
            <dd>iPad 原生 Worker、跨架构适配与验证、检查点恢复、屏幕控制、资源硬限制</dd>
          </div>
          <div>
            <dt>项目记录</dt>
            <dd>
              <code>CHANGELOG.md</code> · <code>docs/iterations/</code> ·{' '}
              <code>docs/ROADMAP.md</code>
            </dd>
          </div>
        </dl>
      </section>
    </div>
  );
}
createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>,
);
