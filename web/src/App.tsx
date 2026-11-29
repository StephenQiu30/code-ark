import { useCallback, useEffect, useState } from 'react';
import {
  CheckCircle2,
  Copy,
  Play,
  RefreshCw,
  Square,
  Terminal,
  Trash2,
  XCircle,
} from 'lucide-react';

interface ServiceSpec {
  id: string;
  name: string;
  category: string;
  dirName: string;
  summary: string;
  ports: number[];
  dependsOn?: string[];
  hostEndpoint: string;
  containerEndpoint: string;
}

interface SceneSpec {
  id: string;
  name: string;
  description: string;
  services: string[];
}

interface ServiceStatus {
  service: ServiceSpec;
  prepared: boolean;
  hasEnv: boolean;
  running: boolean;
  probe: {
    serviceId: string;
    ready: boolean;
    detail: string;
  };
}

interface PreflightReport {
  dockerReady: boolean;
  dockerVersion?: string;
  composeReady: boolean;
  composeVersion?: string;
  issues?: string[];
}

export default function App() {
  const [preflight, setPreflight] = useState<PreflightReport | null>(null);
  const [scenes, setScenes] = useState<SceneSpec[]>([]);
  const [items, setItems] = useState<ServiceStatus[]>([]);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [message, setMessage] = useState<string | null>(null);
  const [logsModal, setLogsModal] = useState<{ id: string; text: string } | null>(null);

  const refresh = useCallback(async () => {
    const [pfRes, catRes, svcRes] = await Promise.all([
      fetch('/api/preflight').then((r) => r.json()),
      fetch('/api/catalog').then((r) => r.json()),
      fetch('/api/services').then((r) => r.json()),
    ]);
    setPreflight(pfRes);
    setScenes(catRes.scenes ?? []);
    setItems(svcRes.items ?? []);
  }, []);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  async function runAction(url: string, label: string, id: string) {
    setBusyId(id);
    setMessage(null);
    try {
      const res = await fetch(url, { method: 'POST' });
      const data = await res.json();
      if (!res.ok) {
        setMessage(`${label}失败: ${data.error ?? '未知错误'}`);
      } else {
        setMessage(`${label}完成`);
      }
      await refresh();
    } catch (err) {
      setMessage(`${label}异常: ${String(err)}`);
    } finally {
      setBusyId(null);
    }
  }

  async function openLogs(id: string) {
    const res = await fetch(`/api/services/${id}/logs`);
    const data = await res.json();
    setLogsModal({ id, text: data.logs || data.error || '暂无日志' });
  }

  function copyText(text: string) {
    void navigator.clipboard.writeText(text);
    setMessage(`已复制: ${text}`);
  }

  const categories = Array.from(new Set(items.map((i) => i.service.category)));

  return (
    <div className="min-h-screen bg-slate-950 text-slate-100">
      <header className="border-b border-slate-800 bg-slate-900/70 backdrop-blur">
        <div className="mx-auto flex max-w-6xl items-center justify-between px-6 py-4">
          <div>
            <h1 className="text-xl font-bold tracking-tight">Code Ark · 代码方舟</h1>
            <p className="text-xs text-slate-400">本地开发环境一键启动工具箱（Go + Embedded Web）</p>
          </div>
          <div className="flex items-center gap-3 text-xs">
            {preflight && (
              <span
                className={`inline-flex items-center gap-1.5 rounded-full px-3 py-1 font-medium ${
                  preflight.dockerReady && preflight.composeReady
                    ? 'bg-emerald-500/15 text-emerald-300'
                    : 'bg-rose-500/15 text-rose-300'
                }`}
              >
                {preflight.dockerReady && preflight.composeReady ? (
                  <>
                    <CheckCircle2 className="h-3.5 w-3.5" />
                    Docker {preflight.dockerVersion} · Compose {preflight.composeVersion}
                  </>
                ) : (
                  <>
                    <XCircle className="h-3.5 w-3.5" />
                    Docker / Compose 未就绪
                  </>
                )}
              </span>
            )}
            <button
              onClick={() => void refresh()}
              className="inline-flex items-center gap-1.5 rounded-lg border border-slate-700 bg-slate-800 px-3 py-1.5 font-medium hover:bg-slate-700"
            >
              <RefreshCw className="h-3.5 w-3.5" />
              刷新
            </button>
          </div>
        </div>
      </header>

      <main className="mx-auto max-w-6xl space-y-8 px-6 py-8">
        {message && (
          <div className="rounded-lg border border-sky-500/30 bg-sky-500/10 px-4 py-2.5 text-sm text-sky-200">
            {message}
          </div>
        )}

        <section>
          <h2 className="mb-4 text-base font-semibold text-slate-200">场景预设（一键启动）</h2>
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {scenes.map((sc) => (
              <div
                key={sc.id}
                className="flex flex-col justify-between rounded-xl border border-slate-800 bg-slate-900/60 p-4"
              >
                <div>
                  <h3 className="font-semibold text-slate-100">{sc.name}</h3>
                  <p className="mt-1 text-xs text-slate-400">{sc.description}</p>
                  <div className="mt-3 flex flex-wrap gap-1.5">
                    {sc.services.map((s) => (
                      <span
                        key={s}
                        className="rounded bg-slate-800 px-2 py-0.5 text-[11px] text-slate-300"
                      >
                        {s}
                      </span>
                    ))}
                  </div>
                </div>
                <button
                  disabled={busyId !== null}
                  onClick={() => void runAction(`/api/scenes/${sc.id}/up`, `启动场景 ${sc.name}`, sc.id)}
                  className="mt-4 inline-flex items-center justify-center gap-1.5 rounded-lg bg-sky-600 px-3 py-2 text-xs font-semibold text-white hover:bg-sky-500 disabled:opacity-50"
                >
                  <Play className="h-3.5 w-3.5" />
                  {busyId === sc.id ? '启动中...' : '一键启动'}
                </button>
              </div>
            ))}
          </div>
        </section>

        {categories.map((cat) => (
          <section key={cat}>
            <h2 className="mb-3 text-base font-semibold text-slate-200">{cat}</h2>
            <div className="grid gap-4 md:grid-cols-2">
              {items
                .filter((i) => i.service.category === cat)
                .map(({ service: s, running, probe }) => (
                  <div
                    key={s.id}
                    className="rounded-xl border border-slate-800 bg-slate-900/50 p-4"
                  >
                    <div className="flex items-start justify-between gap-2">
                      <div>
                        <div className="flex items-center gap-2">
                          <h3 className="font-semibold">{s.name}</h3>
                          <span className="text-xs text-slate-500">({s.id})</span>
                        </div>
                        <p className="mt-1 text-xs text-slate-400">{s.summary}</p>
                      </div>
                      <span
                        className={`rounded-full px-2.5 py-0.5 text-[11px] font-medium ${
                          probe.ready
                            ? 'bg-emerald-500/15 text-emerald-300'
                            : running
                              ? 'bg-amber-500/15 text-amber-300'
                              : 'bg-slate-800 text-slate-400'
                        }`}
                      >
                        {probe.ready ? '已就绪' : running ? '运行中' : '未启动'}
                      </span>
                    </div>

                    <div className="mt-3 space-y-1 text-xs text-slate-400">
                      <div className="flex items-center justify-between gap-2">
                        <span className="truncate">宿主机: {s.hostEndpoint}</span>
                        <button
                          onClick={() => copyText(s.hostEndpoint)}
                          className="text-slate-400 hover:text-slate-200"
                          title="复制宿主机地址"
                        >
                          <Copy className="h-3.5 w-3.5" />
                        </button>
                      </div>
                      <div className="flex items-center justify-between gap-2">
                        <span className="truncate">容器内: {s.containerEndpoint}</span>
                        <button
                          onClick={() => copyText(s.containerEndpoint)}
                          className="text-slate-400 hover:text-slate-200"
                          title="复制容器内地址"
                        >
                          <Copy className="h-3.5 w-3.5" />
                        </button>
                      </div>
                    </div>

                    <div className="mt-4 flex flex-wrap gap-2">
                      <button
                        disabled={busyId !== null}
                        onClick={() => void runAction(`/api/services/${s.id}/up`, `启动 ${s.name}`, s.id)}
                        className="inline-flex items-center gap-1 rounded-lg bg-emerald-600/90 px-3 py-1.5 text-xs font-medium text-white hover:bg-emerald-500 disabled:opacity-50"
                      >
                        <Play className="h-3 w-3" /> 启动
                      </button>
                      <button
                        disabled={busyId !== null}
                        onClick={() => void runAction(`/api/services/${s.id}/stop`, `停止 ${s.name}`, s.id)}
                        className="inline-flex items-center gap-1 rounded-lg border border-slate-700 bg-slate-800 px-3 py-1.5 text-xs font-medium hover:bg-slate-700 disabled:opacity-50"
                      >
                        <Square className="h-3 w-3" /> 停止
                      </button>
                      <button
                        disabled={busyId !== null}
                        onClick={() => void runAction(`/api/services/${s.id}/down`, `移除 ${s.name}`, s.id)}
                        className="inline-flex items-center gap-1 rounded-lg border border-slate-700 bg-slate-800 px-3 py-1.5 text-xs font-medium text-rose-300 hover:bg-slate-700 disabled:opacity-50"
                      >
                        <Trash2 className="h-3 w-3" /> Down
                      </button>
                      <button
                        onClick={() => void openLogs(s.id)}
                        className="inline-flex items-center gap-1 rounded-lg border border-slate-700 bg-slate-800 px-3 py-1.5 text-xs font-medium hover:bg-slate-700"
                      >
                        <Terminal className="h-3 w-3" /> 日志
                      </button>
                    </div>
                  </div>
                ))}
            </div>
          </section>
        ))}
      </main>

      {logsModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/70 p-4">
          <div className="flex max-h-[80vh] w-full max-w-3xl flex-col rounded-xl border border-slate-700 bg-slate-900">
            <div className="flex items-center justify-between border-b border-slate-800 px-4 py-3">
              <span className="text-sm font-semibold">服务日志：{logsModal.id}</span>
              <button
                onClick={() => setLogsModal(null)}
                className="rounded px-2 py-1 text-xs text-slate-400 hover:bg-slate-800 hover:text-white"
              >
                关闭
              </button>
            </div>
            <pre className="overflow-auto p-4 font-mono text-xs leading-relaxed text-slate-300">
              {logsModal.text}
            </pre>
          </div>
        </div>
      )}
    </div>
  );
}
