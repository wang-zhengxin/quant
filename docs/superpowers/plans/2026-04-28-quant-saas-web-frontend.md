# QuantSaaS Web Frontend Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the complete Phase 12 QuantSaaS web frontend in `web-frontend/` as a runnable React application with Cosmic Dark Terminal styling, full page map, API service boundaries, and centralized mock fallback data.

**Architecture:** The frontend is an independent Vite React app. Components never call `fetch` directly; pages use TanStack Query hooks backed by domain services, and services choose real `/api/v1/*` calls or mock fallback data. User-facing copy is centralized in i18n dictionaries so internal trading-system terms do not leak into the UI.

**Tech Stack:** React 18, TypeScript, Vite, Tailwind CSS v4, React Router v6, TanStack Query, Zustand, Recharts, motion/react, lucide-react, Vitest, Testing Library.

---

## Scope Check

The approved spec covers one subsystem: the web frontend. It has many pages, but they share one routing shell, one visual system, one service layer, and one mock data boundary, so this should remain one implementation plan.

## File Structure Map

Create or modify these files under `web-frontend/`.

### Project configuration

- `package.json` — scripts and dependencies.
- `index.html` — root HTML and font preconnects.
- `vite.config.ts` — React, Tailwind v4, Vitest setup.
- `tsconfig.json`, `tsconfig.app.json`, `tsconfig.node.json` — TypeScript settings from Vite plus strict mode.
- `src/test/setup.ts` — Testing Library jest-dom setup.

### Application shell

- `src/main.tsx` — React root bootstrapping.
- `src/app/App.tsx` — top-level providers and router.
- `src/app/providers.tsx` — QueryClient, BrowserRouter, AuthProvider, I18nProvider.
- `src/app/router.tsx` — route tree and feature-gated route helper.
- `src/app/AuthProvider.tsx` — restores auth token and exposes auth actions.
- `src/app/AuthScaffold.tsx` — centered auth layout.
- `src/app/AppShell.tsx` — sidebar, topbar, and outlet layout.
- `src/app/AppBackground.tsx` — animated/static Cosmic Dark Terminal background.

### Stores and i18n

- `src/stores/authStore.ts` — token and user persistence.
- `src/stores/systemStatusStore.ts` — latest system status snapshot when needed outside Query.
- `src/i18n/I18nProvider.tsx` — locale state and translation hook.
- `src/i18n/zh.ts` — Chinese strings.
- `src/i18n/en.ts` — English strings.

### Shared domain, config, services, mock data, utilities

- `src/shared/types/domain.ts` — frontend domain types.
- `src/shared/config/features.ts` — feature flags.
- `src/shared/config/navigation.ts` — sidebar items.
- `src/shared/config/strategyCatalog.ts` — strategy display catalog.
- `src/shared/mock/data.ts` — mock instances, equity, optimization tasks, parameter records, backtests, system status.
- `src/shared/mock/server.ts` — mock mutations and query helpers.
- `src/shared/services/apiClient.ts` — fetch wrapper and mock fallback helper.
- `src/shared/services/auth.ts` — auth endpoints.
- `src/shared/services/instances.ts` — instance endpoints.
- `src/shared/services/dashboard.ts` — dashboard endpoints.
- `src/shared/services/evolution.ts` — optimization endpoints.
- `src/shared/services/backtests.ts` — backtest endpoints.
- `src/shared/services/system.ts` — system-status endpoints.
- `src/shared/utils/cn.ts` — class name merge helper.
- `src/shared/utils/format.ts` — money, percent, asset quantity, date formatting.
- `src/shared/utils/status.ts` — status mapping.

### Shared UI

- `src/shared/ui/Card.tsx` — glass card primitive.
- `src/shared/ui/Button.tsx` — button primitive.
- `src/shared/ui/Input.tsx` — input primitive.
- `src/shared/ui/StatusBadge.tsx` — user-facing status pill.
- `src/shared/ui/Tabs.tsx` — simple tabs primitive.
- `src/shared/ui/Skeleton.tsx` — skeleton components.
- `src/shared/ui/ConfirmInline.tsx` — inline confirmation pattern.

### Feature pages

- `src/features/auth/LoginPage.tsx` — login page.
- `src/features/auth/RegisterPage.tsx` — register page.
- `src/features/dashboard/DashboardPage.tsx` — dashboard container.
- `src/features/dashboard/components/InstanceSelector.tsx` — instance list and actions.
- `src/features/dashboard/components/StrategyOverviewCard.tsx` — asset overview.
- `src/features/dashboard/components/PnLChart.tsx` — Recharts equity chart.
- `src/features/dashboard/components/StrategyJourneyCard.tsx` — milestones.
- `src/features/strategies/TemplatesPage.tsx` — strategy template catalog.
- `src/features/strategies/InstanceListPage.tsx` — instance list.
- `src/features/strategies/InstanceCreatePage.tsx` — two-step create flow.
- `src/features/evolution/EvolutionPage.tsx` — optimization lab.
- `src/features/evolution/components/EvolutionPanel.tsx` — task controls/progress.
- `src/features/evolution/components/GenomeLibrary.tsx` — parameter library.
- `src/features/agents/AgentsPage.tsx` — execution-end management.
- `src/features/backtesting/BacktestingPage.tsx` — backtest flow.
- `src/features/settings/SettingsPage.tsx` — account/language page.

### Tests

- `src/shared/utils/format.test.ts` — formatting.
- `src/shared/config/features.test.ts` — feature flags.
- `src/shared/services/mockFallback.test.ts` — mock fallback path.
- `src/i18n/copy.test.ts` — visible-copy forbidden-term scan.
- `src/app/router.test.tsx` — auth and route smoke tests.

---

## Task 1: Scaffold the React app and install dependencies

**Files:**
- Create: `web-frontend/package.json`
- Create: `web-frontend/index.html`
- Create: `web-frontend/vite.config.ts`
- Create: `web-frontend/src/test/setup.ts`

- [ ] **Step 1: Scaffold Vite React TypeScript app**

Run from `/Users/lewis/AI/量化交易`:

```bash
npm create vite@latest web-frontend -- --template react-ts
```

Expected: command creates `web-frontend/` with a React TypeScript Vite app.

- [ ] **Step 2: Install runtime dependencies**

Run:

```bash
cd web-frontend && npm install @tanstack/react-query zustand react-router-dom recharts motion lucide-react clsx tailwind-merge @radix-ui/react-tabs @radix-ui/react-dialog @radix-ui/react-dropdown-menu
```

Expected: packages are added to `dependencies`.

- [ ] **Step 3: Install development dependencies**

Run:

```bash
cd web-frontend && npm install -D tailwindcss @tailwindcss/vite vitest jsdom @testing-library/react @testing-library/jest-dom @testing-library/user-event
```

Expected: packages are added to `devDependencies`.

- [ ] **Step 4: Replace `vite.config.ts` with Tailwind and Vitest config**

Write `web-frontend/vite.config.ts`:

```ts
import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig({
  plugins: [react(), tailwindcss()],
  test: {
    environment: 'jsdom',
    globals: true,
    setupFiles: './src/test/setup.ts',
    css: true,
  },
});
```

- [ ] **Step 5: Add Testing Library setup**

Create `web-frontend/src/test/setup.ts`:

```ts
import '@testing-library/jest-dom/vitest';
```

- [ ] **Step 6: Update `package.json` scripts**

Ensure `web-frontend/package.json` scripts contain:

```json
{
  "scripts": {
    "dev": "vite",
    "build": "tsc -b && vite build",
    "lint": "eslint .",
    "preview": "vite preview",
    "test": "vitest"
  }
}
```

- [ ] **Step 7: Verify scaffold builds**

Run:

```bash
cd web-frontend && npm run build
```

Expected: build succeeds with Vite output in `dist/`.

- [ ] **Step 8: Commit scaffold**

```bash
git add web-frontend/package.json web-frontend/package-lock.json web-frontend/index.html web-frontend/vite.config.ts web-frontend/src/test/setup.ts
git commit -m "feat: scaffold quant web frontend"
```

---

## Task 2: Add global theme, formatting utilities, status mappings, and copy guard tests

**Files:**
- Create: `web-frontend/src/index.css`
- Create: `web-frontend/src/shared/utils/cn.ts`
- Create: `web-frontend/src/shared/utils/format.ts`
- Create: `web-frontend/src/shared/utils/status.ts`
- Create: `web-frontend/src/shared/utils/format.test.ts`
- Create: `web-frontend/src/i18n/zh.ts`
- Create: `web-frontend/src/i18n/en.ts`
- Create: `web-frontend/src/i18n/copy.test.ts`
- Modify: `web-frontend/src/main.tsx`

- [ ] **Step 1: Write failing formatting tests**

Create `web-frontend/src/shared/utils/format.test.ts`:

```ts
import { describe, expect, it } from 'vitest';
import { formatAsset, formatMoney, formatPercent } from './format';

import { getStatusLabel } from './status';

describe('format utilities', () => {
  it('formats money with two decimals', () => {
    expect(formatMoney(123456.789)).toBe('123,456.79 USDT');
  });

  it('formats asset quantities with six decimals', () => {
    expect(formatAsset(1.23456789, 'BTC')).toBe('1.234568 BTC');
  });

  it('formats percent values with sign and two decimals', () => {
    expect(formatPercent(0.12345)).toBe('+12.35%');
    expect(formatPercent(-0.045)).toBe('-4.50%');
  });

  it('maps instance status to user-facing labels', () => {
    expect(getStatusLabel('running')).toBe('运行中');
    expect(getStatusLabel('stopped')).toBe('已暂停');
    expect(getStatusLabel('error')).toBe('异常');
  });
});
```

- [ ] **Step 2: Run formatting tests and confirm failure**

Run:

```bash
cd web-frontend && npm run test -- --run src/shared/utils/format.test.ts
```

Expected: FAIL because `format.ts` and `status.ts` do not exist yet.

- [ ] **Step 3: Implement class merge helper**

Create `web-frontend/src/shared/utils/cn.ts`:

```ts
import { clsx, type ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}
```

- [ ] **Step 4: Implement formatting utilities**

Create `web-frontend/src/shared/utils/format.ts`:

```ts
export function formatMoney(value: number, currency = 'USDT') {
  return `${new Intl.NumberFormat('en-US', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(value)} ${currency}`;
}

export function formatAsset(value: number, symbol = 'BTC') {
  return `${new Intl.NumberFormat('en-US', {
    minimumFractionDigits: 6,
    maximumFractionDigits: 6,
  }).format(value)} ${symbol}`;
}

export function formatPercent(value: number) {
  const sign = value > 0 ? '+' : '';
  return `${sign}${(value * 100).toFixed(2)}%`;
}

export function formatCompactDate(value: string) {
  return new Intl.DateTimeFormat('zh-CN', {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  }).format(new Date(value));
}

export function formatRelativeDays(value: string) {
  const diffMs = Date.now() - new Date(value).getTime();
  const days = Math.max(0, Math.floor(diffMs / 86_400_000));
  if (days === 0) return '今天';
  if (days === 1) return '1天前';
  return `${days}天前`;
}
```

- [ ] **Step 5: Implement user-facing status mapping**

Create `web-frontend/src/shared/utils/status.ts`:

```ts
export type InstanceStatus = 'running' | 'stopped' | 'error';
export type EngineStatus = 'running' | 'paused' | 'halted';

const instanceLabels: Record<InstanceStatus, string> = {
  running: '运行中',
  stopped: '已暂停',
  error: '异常',
};

const engineLabels: Record<EngineStatus, string> = {
  running: '运行中',
  paused: '已暂停',
  halted: '已中断',
};

export function getStatusLabel(status: InstanceStatus) {
  return instanceLabels[status];
}

export function getEngineStatusLabel(status: EngineStatus) {
  return engineLabels[status];
}
```

- [ ] **Step 6: Add i18n dictionaries with safe user-facing copy**

Create `web-frontend/src/i18n/zh.ts`:

```ts
export const zh = {
  nav: {
    dashboard: '总览',
    templates: '策略模板',
    instances: '实例管理',
    evolution: '参数优化',
    agents: '执行端',
    backtesting: '回测分析',
    settings: '设置',
  },
  common: {
    appName: 'QuantSaaS',
    slogan: '全天候智能量化管理工具',
    login: '登录',
    register: '注册',
    logout: '退出登录',
    loading: '加载中',
    save: '保存',
    cancel: '取消',
    confirm: '确认',
    delete: '删除',
    start: '启动',
    pause: '暂停',
    online: '在线',
    offline: '离线',
  },
  assets: {
    total: '总资产',
    longTerm: '长期持仓',
    active: '活跃仓位',
    available: '可用资金',
    sealed: '封存资产',
  },
  optimization: {
    title: '参数优化实验室',
    candidate: '候选参数',
    currentBest: '当前最优参数',
    archived: '历史归档',
    startNew: '启动新一轮优化',
    promote: '晋升为最优',
  },
};

export type TranslationDictionary = typeof zh;
```

Create `web-frontend/src/i18n/en.ts`:

```ts
import type { TranslationDictionary } from './zh';

export const en: TranslationDictionary = {
  nav: {
    dashboard: 'Dashboard',
    templates: 'Strategies',
    instances: 'Instances',
    evolution: 'Optimization',
    agents: 'Execution App',
    backtesting: 'Backtesting',
    settings: 'Settings',
  },
  common: {
    appName: 'QuantSaaS',
    slogan: 'Always-on intelligent quantitative management',
    login: 'Sign in',
    register: 'Create account',
    logout: 'Sign out',
    loading: 'Loading',
    save: 'Save',
    cancel: 'Cancel',
    confirm: 'Confirm',
    delete: 'Delete',
    start: 'Start',
    pause: 'Pause',
    online: 'Online',
    offline: 'Offline',
  },
  assets: {
    total: 'Total assets',
    longTerm: 'Long-term position',
    active: 'Active position',
    available: 'Available funds',
    sealed: 'Sealed assets',
  },
  optimization: {
    title: 'Parameter Optimization Lab',
    candidate: 'Candidate parameters',
    currentBest: 'Current best parameters',
    archived: 'Archived parameters',
    startNew: 'Start optimization',
    promote: 'Promote to best',
  },
};
```

- [ ] **Step 7: Add forbidden visible-copy scan test**

Create `web-frontend/src/i18n/copy.test.ts`:

```ts
import { describe, expect, it } from 'vitest';
import { en } from './en';
import { zh } from './zh';

const forbidden = [
  'DeadBTC',
  'FloatBTC',
  'Step()',
  'TheoreticalUSD',
  'VolatilityRatio',
  'lunar',
  'challenger',
  'champion',
];

function flatten(value: unknown): string[] {
  if (typeof value === 'string') return [value];
  if (!value || typeof value !== 'object') return [];
  return Object.values(value).flatMap(flatten);
}

describe('visible copy', () => {
  it('does not expose internal terms', () => {
    const copy = [...flatten(zh), ...flatten(en)].join('\n');
    for (const term of forbidden) {
      expect(copy).not.toContain(term);
    }
  });
});
```

- [ ] **Step 8: Add Tailwind v4 theme and global styles**

Replace `web-frontend/src/index.css`:

```css
@import url('https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700;800&family=JetBrains+Mono:wght@400;500;600;700&display=swap');
@import 'tailwindcss';

@theme {
  --color-qs-bg: #0f1115;
  --color-qs-accent: #2dd4bf;
  --color-qs-danger: #f87171;
  --color-qs-warn: #fbbf24;
  --color-qs-safe: #34d399;
  --font-sans: 'Inter', ui-sans-serif, system-ui, sans-serif;
  --font-mono: 'JetBrains Mono', ui-monospace, SFMono-Regular, monospace;
}

:root {
  color: #e2e8f0;
  background: #020617;
  font-family: var(--font-sans);
  font-synthesis: none;
  text-rendering: optimizeLegibility;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
}

* {
  box-sizing: border-box;
}

html,
body,
#root {
  min-height: 100%;
  margin: 0;
}

body {
  min-width: 320px;
  overflow: hidden;
}

button,
input,
select,
textarea {
  font: inherit;
}

.custom-scrollbar::-webkit-scrollbar {
  width: 6px;
  height: 6px;
}

.custom-scrollbar::-webkit-scrollbar-thumb {
  background: #334155;
  border-radius: 999px;
}

.custom-scrollbar::-webkit-scrollbar-track {
  background: transparent;
}

.qs-bento-grid {
  display: grid;
  grid-template-columns: repeat(1, minmax(0, 1fr));
  gap: 1rem;
}

@media (min-width: 768px) {
  .qs-bento-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (min-width: 1024px) {
  .qs-bento-grid {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}
```

- [ ] **Step 9: Run tests and build**

Run:

```bash
cd web-frontend && npm run test -- --run src/shared/utils/format.test.ts src/i18n/copy.test.ts && npm run build
```

Expected: tests PASS and build succeeds.

- [ ] **Step 10: Commit utilities and theme**

```bash
git add web-frontend/src/index.css web-frontend/src/shared/utils web-frontend/src/i18n web-frontend/src/test web-frontend/vite.config.ts
git commit -m "feat: add frontend theme utilities and copy guard"
```

---

## Task 3: Add domain types, mock data, mock server, and API client

**Files:**
- Create: `web-frontend/src/shared/types/domain.ts`
- Create: `web-frontend/src/shared/mock/data.ts`
- Create: `web-frontend/src/shared/mock/server.ts`
- Create: `web-frontend/src/shared/services/apiClient.ts`
- Create: `web-frontend/src/shared/services/mockFallback.test.ts`

- [ ] **Step 1: Write failing mock fallback test**

Create `web-frontend/src/shared/services/mockFallback.test.ts`:

```ts
import { describe, expect, it } from 'vitest';
import { withMockFallback } from './apiClient';

describe('withMockFallback', () => {
  it('returns real data when the real request succeeds', async () => {
    const result = await withMockFallback(() => Promise.resolve('real'), () => 'mock');
    expect(result).toBe('real');
  });

  it('returns mock data when the real request fails', async () => {
    const result = await withMockFallback(
      () => Promise.reject(new Error('network unavailable')),
      () => 'mock',
    );
    expect(result).toBe('mock');
  });
});
```

- [ ] **Step 2: Run test and confirm failure**

Run:

```bash
cd web-frontend && npm run test -- --run src/shared/services/mockFallback.test.ts
```

Expected: FAIL because `apiClient.ts` does not exist yet.

- [ ] **Step 3: Define frontend domain types**

Create `web-frontend/src/shared/types/domain.ts`:

```ts
import type { EngineStatus, InstanceStatus } from '../utils/status';

export type UserRole = 'user' | 'lab' | 'admin';

export interface User {
  id: string;
  email: string;
  role: UserRole;
}

export interface AuthResponse {
  token: string;
  user: User;
}

export interface SystemStatus {
  apiConfigured: boolean;
  agentOnline: boolean;
  engineStatus: EngineStatus;
  lastHeartbeatAt: string;
  agentVersion: string;
}

export interface StrategyTemplate {
  id: string;
  name: string;
  description: string;
  markets: string[];
  exchange: string;
  color: string;
  supportsOptimization: boolean;
}

export interface StrategyInstance {
  id: string;
  name: string;
  templateId: string;
  templateName: string;
  symbol: string;
  status: InstanceStatus;
  totalAssets: number;
  longTermPosition: number;
  activePosition: number;
  availableFunds: number;
  sealedAssets: number;
  createdAt: string;
  lastDecisionAt: string;
  decisionCount: number;
  monthlyTrades: number;
}

export interface EquitySnapshot {
  time: string;
  totalAssets: number;
  passiveBenchmark: number;
}

export type OptimizationTaskStatus = 'idle' | 'running' | 'completed' | 'failed';

export interface OptimizationTask {
  id: string;
  instanceId: string;
  status: OptimizationTaskStatus;
  currentGeneration: number;
  maxGenerations: number;
  bestScore: number;
  maxDrawdown: number;
  startedAt: string;
  finishedAt?: string;
}

export type ParameterRecordRole = 'candidate' | 'current_best' | 'archived';

export interface ParameterRecord {
  id: string;
  role: ParameterRecordRole;
  createdAt: string;
  scoreTotal: number;
  maxDrawdown: number;
  scores: {
    sixMonths: number;
    twoYears: number;
    fiveYears: number;
    fullHistory: number;
  };
}

export type BacktestStatus = 'queued' | 'running' | 'completed' | 'failed';

export interface BacktestResult {
  id: string;
  status: BacktestStatus;
  totalReturn: number;
  alphaToPassive: number;
  maxDrawdown: number;
  sharpe: number;
  snapshots: EquitySnapshot[];
  windowScores: ParameterRecord['scores'];
}
```

- [ ] **Step 4: Add mock data**

Create `web-frontend/src/shared/mock/data.ts` with three instances, equity snapshots, one running optimization task, parameter records, one completed backtest, and system status. Use this exact shape:

```ts
import type {
  BacktestResult,
  EquitySnapshot,
  OptimizationTask,
  ParameterRecord,
  StrategyInstance,
  SystemStatus,
} from '../types/domain';

const now = new Date('2026-04-28T10:00:00.000Z');

function isoDaysAgo(days: number) {
  return new Date(now.getTime() - days * 86_400_000).toISOString();
}

export const mockSystemStatus: SystemStatus = {
  apiConfigured: true,
  agentOnline: true,
  engineStatus: 'running',
  lastHeartbeatAt: isoDaysAgo(0),
  agentVersion: '0.9.4',
};

export const mockInstances: StrategyInstance[] = [
  {
    id: 'inst-1',
    name: 'BTC 稳健水库',
    templateId: 'dynamic-balance-btc',
    templateName: '动态均衡策略',
    symbol: 'BTC/USDT',
    status: 'running',
    totalAssets: 128430.57,
    longTermPosition: 1.2584,
    activePosition: 0.4387,
    availableFunds: 24500.18,
    sealedAssets: 0.12,
    createdAt: isoDaysAgo(42),
    lastDecisionAt: isoDaysAgo(0),
    decisionCount: 238,
    monthlyTrades: 18,
  },
  {
    id: 'inst-2',
    name: 'ETH 增长组合',
    templateId: 'dynamic-balance-eth',
    templateName: '动态均衡策略',
    symbol: 'ETH/USDT',
    status: 'stopped',
    totalAssets: 58620.33,
    longTermPosition: 8.4,
    activePosition: 2.15,
    availableFunds: 9850.0,
    sealedAssets: 0,
    createdAt: isoDaysAgo(18),
    lastDecisionAt: isoDaysAgo(2),
    decisionCount: 74,
    monthlyTrades: 7,
  },
  {
    id: 'inst-3',
    name: 'SOL 观察仓',
    templateId: 'dynamic-balance-sol',
    templateName: '动态均衡策略',
    symbol: 'SOL/USDT',
    status: 'error',
    totalAssets: 17240.91,
    longTermPosition: 120.0,
    activePosition: 34.5,
    availableFunds: 2100.0,
    sealedAssets: 0,
    createdAt: isoDaysAgo(7),
    lastDecisionAt: isoDaysAgo(1),
    decisionCount: 21,
    monthlyTrades: 3,
  },
];

export const mockEquitySnapshots: EquitySnapshot[] = Array.from({ length: 90 }, (_, index) => {
  const drift = index * 430;
  const wave = Math.sin(index / 5) * 1800;
  return {
    time: isoDaysAgo(89 - index),
    totalAssets: 86_000 + drift + wave,
    passiveBenchmark: 83_500 + index * 360 + Math.sin(index / 7) * 1100,
  };
});

export const mockOptimizationTasks: OptimizationTask[] = [
  {
    id: 'opt-20260428',
    instanceId: 'inst-1',
    status: 'running',
    currentGeneration: 14,
    maxGenerations: 25,
    bestScore: 0.1842,
    maxDrawdown: 0.214,
    startedAt: isoDaysAgo(0),
  },
  {
    id: 'opt-20260412',
    instanceId: 'inst-1',
    status: 'completed',
    currentGeneration: 25,
    maxGenerations: 25,
    bestScore: 0.1638,
    maxDrawdown: 0.236,
    startedAt: isoDaysAgo(16),
    finishedAt: isoDaysAgo(15),
  },
];

export const mockParameterRecords: ParameterRecord[] = [
  {
    id: 'param-current',
    role: 'current_best',
    createdAt: isoDaysAgo(15),
    scoreTotal: 0.1638,
    maxDrawdown: 0.236,
    scores: { sixMonths: 0.092, twoYears: 0.141, fiveYears: 0.166, fullHistory: 0.188 },
  },
  {
    id: 'param-candidate-1',
    role: 'candidate',
    createdAt: isoDaysAgo(0),
    scoreTotal: 0.1842,
    maxDrawdown: 0.214,
    scores: { sixMonths: 0.121, twoYears: 0.166, fiveYears: 0.192, fullHistory: 0.204 },
  },
  {
    id: 'param-archive-1',
    role: 'archived',
    createdAt: isoDaysAgo(35),
    scoreTotal: 0.1284,
    maxDrawdown: 0.271,
    scores: { sixMonths: 0.076, twoYears: 0.114, fiveYears: 0.136, fullHistory: 0.151 },
  },
];

export const mockBacktestResult: BacktestResult = {
  id: 'bt-1',
  status: 'completed',
  totalReturn: 0.4721,
  alphaToPassive: 0.1184,
  maxDrawdown: 0.236,
  sharpe: 1.42,
  snapshots: mockEquitySnapshots,
  windowScores: mockParameterRecords[0].scores,
};
```

- [ ] **Step 5: Add mutable mock server helpers**

Create `web-frontend/src/shared/mock/server.ts`:

```ts
import type { BacktestResult, OptimizationTask, StrategyInstance } from '../types/domain';
import {
  mockBacktestResult,
  mockEquitySnapshots,
  mockInstances,
  mockOptimizationTasks,
  mockParameterRecords,
  mockSystemStatus,
} from './data';

let instances = [...mockInstances];
let tasks = [...mockOptimizationTasks];

export const mockServer = {
  login(email: string) {
    return {
      token: `mock-token-${Date.now()}`,
      user: { id: 'user-1', email, role: 'lab' as const },
    };
  },
  me() {
    return { id: 'user-1', email: 'demo@quantsaas.local', role: 'lab' as const };
  },
  systemStatus() {
    return mockSystemStatus;
  },
  listInstances() {
    return instances;
  },
  createInstance(input: Pick<StrategyInstance, 'name' | 'templateId'> & { symbol: string; initialCapital: number }) {
    const instance: StrategyInstance = {
      id: `inst-${instances.length + 1}`,
      name: input.name,
      templateId: input.templateId,
      templateName: '动态均衡策略',
      symbol: input.symbol,
      status: 'stopped',
      totalAssets: input.initialCapital,
      longTermPosition: 0,
      activePosition: 0,
      availableFunds: input.initialCapital,
      sealedAssets: 0,
      createdAt: new Date().toISOString(),
      lastDecisionAt: new Date().toISOString(),
      decisionCount: 0,
      monthlyTrades: 0,
    };
    instances = [instance, ...instances];
    return instance;
  },
  updateInstanceStatus(id: string, status: StrategyInstance['status']) {
    instances = instances.map((item) => (item.id === id ? { ...item, status } : item));
    return instances.find((item) => item.id === id);
  },
  deleteInstance(id: string) {
    instances = instances.filter((item) => item.id !== id);
    return { ok: true };
  },
  equitySnapshots() {
    return mockEquitySnapshots;
  },
  listOptimizationTasks(): OptimizationTask[] {
    return tasks;
  },
  startOptimization(instanceId: string, maxGenerations: number) {
    const task: OptimizationTask = {
      id: `opt-${Date.now()}`,
      instanceId,
      status: 'running',
      currentGeneration: 1,
      maxGenerations,
      bestScore: 0.081,
      maxDrawdown: 0.28,
      startedAt: new Date().toISOString(),
    };
    tasks = [task, ...tasks];
    return task;
  },
  parameterRecords() {
    return mockParameterRecords;
  },
  promoteParameter(id: string) {
    return { promotedId: id };
  },
  startBacktest(): BacktestResult {
    return mockBacktestResult;
  },
  getBacktest(): BacktestResult {
    return mockBacktestResult;
  },
};
```

- [ ] **Step 6: Implement API client and fallback helper**

Create `web-frontend/src/shared/services/apiClient.ts`:

```ts
export class ApiRequestError extends Error {
  constructor(
    public readonly status: number,
    message: string,
  ) {
    super(message);
    this.name = 'ApiRequestError';
  }
}

export async function apiClient<T>(path: string, init: RequestInit = {}): Promise<T> {
  const token = localStorage.getItem('qs-auth-token');
  const response = await fetch(path, {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...init.headers,
    },
  });

  if (response.status === 401) {
    localStorage.removeItem('qs-auth-token');
    window.location.assign('/login');
    throw new ApiRequestError(401, '登录已过期，请重新登录');
  }

  if (!response.ok) {
    let message = '请求失败，请稍后重试';
    try {
      const body = (await response.json()) as { message?: string };
      message = body.message ?? message;
    } catch {
      message = response.statusText || message;
    }
    throw new ApiRequestError(response.status, message);
  }

  return (await response.json()) as T;
}

export async function withMockFallback<T>(realRequest: () => Promise<T>, mockRequest: () => T | Promise<T>) {
  if (import.meta.env.VITE_USE_MOCKS === 'true') {
    return mockRequest();
  }

  try {
    return await realRequest();
  } catch (error) {
    if (import.meta.env.DEV) {
      return mockRequest();
    }
    throw error;
  }
}
```

- [ ] **Step 7: Run mock fallback test**

Run:

```bash
cd web-frontend && npm run test -- --run src/shared/services/mockFallback.test.ts
```

Expected: PASS.

- [ ] **Step 8: Commit domain and API foundation**

```bash
git add web-frontend/src/shared/types web-frontend/src/shared/mock web-frontend/src/shared/services web-frontend/src/shared/services/mockFallback.test.ts
git commit -m "feat: add frontend domain and mock api layer"
```

---

## Task 4: Add service modules, feature flags, strategy catalog, and navigation config

**Files:**
- Create: `web-frontend/src/shared/services/auth.ts`
- Create: `web-frontend/src/shared/services/instances.ts`
- Create: `web-frontend/src/shared/services/dashboard.ts`
- Create: `web-frontend/src/shared/services/evolution.ts`
- Create: `web-frontend/src/shared/services/backtests.ts`
- Create: `web-frontend/src/shared/services/system.ts`
- Create: `web-frontend/src/shared/config/features.ts`
- Create: `web-frontend/src/shared/config/features.test.ts`
- Create: `web-frontend/src/shared/config/strategyCatalog.ts`
- Create: `web-frontend/src/shared/config/navigation.ts`

- [ ] **Step 1: Write failing feature flag tests**

Create `web-frontend/src/shared/config/features.test.ts`:

```ts
import { describe, expect, it } from 'vitest';
import { hasFeature } from './features';

describe('feature flags', () => {
  it('enables dashboard and settings for all roles', () => {
    expect(hasFeature('dashboard', 'user')).toBe(true);
    expect(hasFeature('settings', 'user')).toBe(true);
  });

  it('enables optimization and backtesting for lab users', () => {
    expect(hasFeature('strategies', 'lab')).toBe(true);
    expect(hasFeature('backtesting', 'lab')).toBe(true);
  });
});
```

- [ ] **Step 2: Run feature test and confirm failure**

Run:

```bash
cd web-frontend && npm run test -- --run src/shared/config/features.test.ts
```

Expected: FAIL because `features.ts` does not exist yet.

- [ ] **Step 3: Implement feature flags**

Create `web-frontend/src/shared/config/features.ts`:

```ts
import type { UserRole } from '../types/domain';

export type AppFeature = 'dashboard' | 'strategies' | 'agents' | 'risk' | 'backtesting' | 'settings';

const baseFeatures: AppFeature[] = ['dashboard', 'strategies', 'agents', 'settings'];
const labFeatures: AppFeature[] = ['risk', 'backtesting'];

export function hasFeature(feature: AppFeature, role: UserRole = 'lab') {
  if (baseFeatures.includes(feature)) return true;
  if ((role === 'lab' || role === 'admin') && labFeatures.includes(feature)) return true;
  return false;
}
```

- [ ] **Step 4: Add strategy catalog**

Create `web-frontend/src/shared/config/strategyCatalog.ts`:

```ts
import type { StrategyTemplate } from '../types/domain';

export const strategyCatalog: StrategyTemplate[] = [
  {
    id: 'dynamic-balance-btc',
    name: '动态均衡策略',
    description: '在长期配置与短期调仓之间自动保持平衡，适合希望持续参与 BTC 市场的用户。',
    markets: ['BTC/USDT'],
    exchange: 'Bitget Spot',
    color: '#2dd4bf',
    supportsOptimization: true,
  },
  {
    id: 'dynamic-balance-eth',
    name: '以太增长策略',
    description: '面向 ETH 的稳健配置模板，强调资产留存与市场波动中的再平衡。',
    markets: ['ETH/USDT'],
    exchange: 'Bitget Spot',
    color: '#0ea5e9',
    supportsOptimization: true,
  },
  {
    id: 'dynamic-balance-sol',
    name: '高波动观察策略',
    description: '适合小资金观察高波动资产表现，默认采用更保守的资金使用节奏。',
    markets: ['SOL/USDT'],
    exchange: 'Bitget Spot',
    color: '#ff8c6b',
    supportsOptimization: true,
  },
];
```

- [ ] **Step 5: Add navigation config**

Create `web-frontend/src/shared/config/navigation.ts`:

```ts
import {
  Activity,
  BarChart3,
  Bot,
  FlaskConical,
  LayoutDashboard,
  Library,
  Settings,
  WalletCards,
  type LucideIcon,
} from 'lucide-react';
import type { AppFeature } from './features';

export interface NavItem {
  to: string;
  labelKey: string;
  icon: LucideIcon;
  placement: 'main' | 'footer';
  feature?: AppFeature;
  end?: boolean;
}

export const navItems: NavItem[] = [
  { to: '/', labelKey: 'nav.dashboard', icon: LayoutDashboard, placement: 'main', feature: 'dashboard', end: true },
  { to: '/templates', labelKey: 'nav.templates', icon: Library, placement: 'main', feature: 'strategies' },
  { to: '/instances', labelKey: 'nav.instances', icon: WalletCards, placement: 'main', feature: 'strategies' },
  { to: '/evolution', labelKey: 'nav.evolution', icon: FlaskConical, placement: 'main', feature: 'strategies' },
  { to: '/agents', labelKey: 'nav.agents', icon: Bot, placement: 'main', feature: 'agents' },
  { to: '/backtesting', labelKey: 'nav.backtesting', icon: BarChart3, placement: 'main', feature: 'backtesting' },
  { to: '/settings', labelKey: 'nav.settings', icon: Settings, placement: 'footer', feature: 'settings' },
];

export const brandIcon = Activity;
```

- [ ] **Step 6: Add auth service**

Create `web-frontend/src/shared/services/auth.ts`:

```ts
import type { AuthResponse, User } from '../types/domain';
import { mockServer } from '../mock/server';
import { apiClient, withMockFallback } from './apiClient';

export function login(email: string, password: string) {
  return withMockFallback(
    () => apiClient<AuthResponse>('/api/v1/auth/login', { method: 'POST', body: JSON.stringify({ email, password }) }),
    () => mockServer.login(email),
  );
}

export function register(email: string, password: string) {
  return withMockFallback(
    () => apiClient<AuthResponse>('/api/v1/auth/register', { method: 'POST', body: JSON.stringify({ email, password }) }),
    () => mockServer.login(email),
  );
}

export function me() {
  return withMockFallback(() => apiClient<User>('/api/v1/auth/me'), () => mockServer.me());
}
```

- [ ] **Step 7: Add remaining service modules**

Create `web-frontend/src/shared/services/instances.ts`:

```ts
import type { StrategyInstance } from '../types/domain';
import { mockServer } from '../mock/server';
import { apiClient, withMockFallback } from './apiClient';

export interface CreateInstanceInput {
  name: string;
  templateId: string;
  symbol: string;
  initialCapital: number;
  monthlyContribution: number;
  sealedAssets: number;
  riskPreference: number;
}

export function listInstances() {
  return withMockFallback(() => apiClient<StrategyInstance[]>('/api/v1/instances'), () => mockServer.listInstances());
}

export function createInstance(input: CreateInstanceInput) {
  return withMockFallback(
    () => apiClient<StrategyInstance>('/api/v1/instances', { method: 'POST', body: JSON.stringify(input) }),
    () => mockServer.createInstance(input),
  );
}

export function startInstance(id: string) {
  return withMockFallback(
    () => apiClient<StrategyInstance>(`/api/v1/instances/${id}/start`, { method: 'POST' }),
    () => mockServer.updateInstanceStatus(id, 'running')!,
  );
}

export function stopInstance(id: string) {
  return withMockFallback(
    () => apiClient<StrategyInstance>(`/api/v1/instances/${id}/stop`, { method: 'POST' }),
    () => mockServer.updateInstanceStatus(id, 'stopped')!,
  );
}

export function deleteInstance(id: string) {
  return withMockFallback(
    () => apiClient<{ ok: boolean }>(`/api/v1/instances/${id}`, { method: 'DELETE' }),
    () => mockServer.deleteInstance(id),
  );
}
```

Create `web-frontend/src/shared/services/dashboard.ts`:

```ts
import type { EquitySnapshot } from '../types/domain';
import { mockServer } from '../mock/server';
import { apiClient, withMockFallback } from './apiClient';

export function getEquitySnapshots(instanceId: string, range: '7d' | '30d' | '90d') {
  return withMockFallback(
    () => apiClient<EquitySnapshot[]>(`/api/v1/dashboard/equity-snapshots?instance_id=${instanceId}&range=${range}`),
    () => mockServer.equitySnapshots().slice(range === '7d' ? -7 : range === '30d' ? -30 : -90),
  );
}
```

Create `web-frontend/src/shared/services/system.ts`:

```ts
import type { SystemStatus } from '../types/domain';
import { mockServer } from '../mock/server';
import { apiClient, withMockFallback } from './apiClient';

export function getSystemStatus() {
  return withMockFallback(() => apiClient<SystemStatus>('/api/v1/system/status'), () => mockServer.systemStatus());
}
```

Create `web-frontend/src/shared/services/evolution.ts`:

```ts
import type { OptimizationTask, ParameterRecord } from '../types/domain';
import { mockServer } from '../mock/server';
import { apiClient, withMockFallback } from './apiClient';

export interface StartOptimizationInput {
  instanceId: string;
  populationSize: number;
  maxGenerations: number;
  spawnMode: 'inherit' | 'random_once' | 'manual';
  manualJson?: string;
}

export function listOptimizationTasks() {
  return withMockFallback(() => apiClient<OptimizationTask[]>('/api/v1/evolution/tasks'), () => mockServer.listOptimizationTasks());
}

export function startOptimization(input: StartOptimizationInput) {
  return withMockFallback(
    () => apiClient<OptimizationTask>('/api/v1/evolution/tasks', { method: 'POST', body: JSON.stringify(input) }),
    () => mockServer.startOptimization(input.instanceId, input.maxGenerations),
  );
}

export function listParameterRecords() {
  return withMockFallback(() => apiClient<ParameterRecord[]>('/api/v1/evolution/genomes'), () => mockServer.parameterRecords());
}

export function promoteParameter(id: string) {
  return withMockFallback(
    () => apiClient<{ promotedId: string }>(`/api/v1/evolution/tasks/${id}/promote`, { method: 'POST' }),
    () => mockServer.promoteParameter(id),
  );
}
```

Create `web-frontend/src/shared/services/backtests.ts`:

```ts
import type { BacktestResult } from '../types/domain';
import { mockServer } from '../mock/server';
import { apiClient, withMockFallback } from './apiClient';

export interface StartBacktestInput {
  instanceId: string;
  parameterSource: 'current_best' | 'candidate' | 'custom_json';
  parameterId?: string;
  customJson?: string;
}

export function startBacktest(input: StartBacktestInput) {
  return withMockFallback(
    () => apiClient<BacktestResult>('/api/v1/backtests', { method: 'POST', body: JSON.stringify(input) }),
    () => mockServer.startBacktest(),
  );
}

export function getBacktest(id: string) {
  return withMockFallback(() => apiClient<BacktestResult>(`/api/v1/backtests/${id}`), () => mockServer.getBacktest());
}
```

- [ ] **Step 8: Run tests**

Run:

```bash
cd web-frontend && npm run test -- --run src/shared/config/features.test.ts src/shared/services/mockFallback.test.ts
```

Expected: PASS.

- [ ] **Step 9: Commit service modules and config**

```bash
git add web-frontend/src/shared/services web-frontend/src/shared/config
git commit -m "feat: add frontend services and navigation config"
```

---

## Task 5: Add providers, auth store, i18n provider, background, and shared UI primitives

**Files:**
- Create: `web-frontend/src/stores/authStore.ts`
- Create: `web-frontend/src/stores/systemStatusStore.ts`
- Create: `web-frontend/src/i18n/I18nProvider.tsx`
- Create: `web-frontend/src/app/AuthProvider.tsx`
- Create: `web-frontend/src/app/providers.tsx`
- Create: `web-frontend/src/app/AppBackground.tsx`
- Create: `web-frontend/src/app/AuthScaffold.tsx`
- Create: `web-frontend/src/shared/ui/Card.tsx`
- Create: `web-frontend/src/shared/ui/Button.tsx`
- Create: `web-frontend/src/shared/ui/Input.tsx`
- Create: `web-frontend/src/shared/ui/StatusBadge.tsx`
- Create: `web-frontend/src/shared/ui/Tabs.tsx`
- Create: `web-frontend/src/shared/ui/Skeleton.tsx`
- Create: `web-frontend/src/shared/ui/ConfirmInline.tsx`

- [ ] **Step 1: Implement auth store**

Create `web-frontend/src/stores/authStore.ts`:

```ts
import { create } from 'zustand';
import type { User } from '../shared/types/domain';

interface AuthState {
  token: string | null;
  user: User | null;
  loading: boolean;
  setLoading: (loading: boolean) => void;
  login: (token: string, user: User) => void;
  logout: () => void;
}

const storedToken = localStorage.getItem('qs-auth-token');

export const useAuthStore = create<AuthState>((set) => ({
  token: storedToken,
  user: null,
  loading: Boolean(storedToken),
  setLoading: (loading) => set({ loading }),
  login: (token, user) => {
    localStorage.setItem('qs-auth-token', token);
    set({ token, user, loading: false });
  },
  logout: () => {
    localStorage.removeItem('qs-auth-token');
    set({ token: null, user: null, loading: false });
  },
}));
```

- [ ] **Step 2: Implement system status store**

Create `web-frontend/src/stores/systemStatusStore.ts`:

```ts
import { create } from 'zustand';
import type { SystemStatus } from '../shared/types/domain';

interface SystemStatusState {
  status: SystemStatus | null;
  setStatus: (status: SystemStatus) => void;
}

export const useSystemStatusStore = create<SystemStatusState>((set) => ({
  status: null,
  setStatus: (status) => set({ status }),
}));
```

- [ ] **Step 3: Implement i18n provider**

Create `web-frontend/src/i18n/I18nProvider.tsx`:

```tsx
import { createContext, useContext, useMemo, useState, type PropsWithChildren } from 'react';
import { en } from './en';
import { zh, type TranslationDictionary } from './zh';

type Locale = 'zh' | 'en';

interface I18nContextValue {
  locale: Locale;
  setLocale: (locale: Locale) => void;
  t: (key: string) => string;
}

const dictionaries: Record<Locale, TranslationDictionary> = { zh, en };
const I18nContext = createContext<I18nContextValue | null>(null);

function readPath(dictionary: TranslationDictionary, key: string) {
  return key.split('.').reduce<unknown>((value, part) => {
    if (!value || typeof value !== 'object') return undefined;
    return (value as Record<string, unknown>)[part];
  }, dictionary);
}

export function I18nProvider({ children }: PropsWithChildren) {
  const [locale, setLocale] = useState<Locale>(() => (localStorage.getItem('qs-locale') as Locale) || 'zh');

  const value = useMemo<I18nContextValue>(() => ({
    locale,
    setLocale: (next) => {
      localStorage.setItem('qs-locale', next);
      setLocale(next);
    },
    t: (key) => {
      const value = readPath(dictionaries[locale], key);
      return typeof value === 'string' ? value : key;
    },
  }), [locale]);

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>;
}

export function useI18n() {
  const value = useContext(I18nContext);
  if (!value) throw new Error('useI18n must be used inside I18nProvider');
  return value;
}
```

- [ ] **Step 4: Implement AuthProvider**

Create `web-frontend/src/app/AuthProvider.tsx`:

```tsx
import { useEffect, type PropsWithChildren } from 'react';
import { me } from '../shared/services/auth';
import { useAuthStore } from '../stores/authStore';

export function AuthProvider({ children }: PropsWithChildren) {
  const token = useAuthStore((state) => state.token);
  const login = useAuthStore((state) => state.login);
  const logout = useAuthStore((state) => state.logout);
  const setLoading = useAuthStore((state) => state.setLoading);

  useEffect(() => {
    if (!token) {
      setLoading(false);
      return;
    }

    let active = true;
    me()
      .then((user) => {
        if (active) login(token, user);
      })
      .catch(() => {
        if (active) logout();
      })
      .finally(() => {
        if (active) setLoading(false);
      });

    return () => {
      active = false;
    };
  }, [login, logout, setLoading, token]);

  return children;
}
```

- [ ] **Step 5: Implement providers**

Create `web-frontend/src/app/providers.tsx`:

```tsx
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { BrowserRouter } from 'react-router-dom';
import { type PropsWithChildren, useState } from 'react';
import { AuthProvider } from './AuthProvider';
import { I18nProvider } from '../i18n/I18nProvider';

export function AppProviders({ children }: PropsWithChildren) {
  const [queryClient] = useState(() => new QueryClient({
    defaultOptions: {
      queries: {
        retry: 1,
        staleTime: 30_000,
      },
    },
  }));

  return (
    <QueryClientProvider client={queryClient}>
      <I18nProvider>
        <AuthProvider>
          <BrowserRouter>{children}</BrowserRouter>
        </AuthProvider>
      </I18nProvider>
    </QueryClientProvider>
  );
}
```

- [ ] **Step 6: Implement background and scaffold**

Create `web-frontend/src/app/AppBackground.tsx`:

```tsx
import { motion, useReducedMotion } from 'motion/react';

export function AppBackground() {
  const reduceMotion = useReducedMotion();
  const particles = Array.from({ length: 20 }, (_, index) => index);

  return (
    <div className="pointer-events-none fixed inset-0 -z-10 overflow-hidden bg-[#020617]">
      <div className="absolute inset-0 opacity-15 mix-blend-color-dodge [background-image:radial-gradient(circle_at_1px_1px,rgba(255,255,255,0.22)_1px,transparent_0)] [background-size:24px_24px]" />
      <motion.div
        className="absolute -left-32 -top-32 h-96 w-96 rounded-full bg-[#ff8c6b]/35 blur-[120px] mix-blend-screen"
        animate={reduceMotion ? undefined : { x: [0, 28, 0], y: [0, 18, 0] }}
        transition={{ duration: 18, repeat: Infinity, ease: 'easeInOut' }}
      />
      <motion.div
        className="absolute -bottom-40 -right-32 h-[28rem] w-[28rem] rounded-full bg-[#0ea5e9]/30 blur-[140px] mix-blend-screen"
        animate={reduceMotion ? undefined : { x: [0, -32, 0], y: [0, -20, 0] }}
        transition={{ duration: 22, repeat: Infinity, ease: 'easeInOut' }}
      />
      <motion.div
        className="absolute left-1/3 top-1/3 h-80 w-80 rounded-full bg-[#2dd4bf]/20 blur-[100px] mix-blend-screen"
        animate={reduceMotion ? undefined : { scale: [1, 1.12, 1] }}
        transition={{ duration: 16, repeat: Infinity, ease: 'easeInOut' }}
      />
      {!reduceMotion && particles.map((item) => (
        <motion.span
          key={item}
          className="absolute bottom-[-20px] h-1 w-1 rounded-full bg-white/40"
          style={{ left: `${(item * 37) % 100}%` }}
          animate={{ y: ['0vh', '-110vh'], opacity: [0, 0.8, 0] }}
          transition={{ duration: 12 + (item % 7), repeat: Infinity, delay: item * 0.7, ease: 'linear' }}
        />
      ))}
      <motion.div
        className="absolute left-10 top-1/3 h-32 w-32 border border-[#2dd4bf]/25 bg-[#2dd4bf]/5 [clip-path:polygon(50%_0%,100%_38%,82%_100%,18%_100%,0%_38%)]"
        animate={reduceMotion ? undefined : { y: [0, -16, 0] }}
        transition={{ duration: 14, repeat: Infinity, ease: 'easeInOut' }}
      />
      <motion.div
        className="absolute right-16 top-1/4 h-28 w-44 skew-x-[-18deg] border border-[#ff8c6b]/25 bg-[#ff8c6b]/5"
        animate={reduceMotion ? undefined : { y: [0, 18, 0] }}
        transition={{ duration: 17, repeat: Infinity, ease: 'easeInOut' }}
      />
    </div>
  );
}
```

Create `web-frontend/src/app/AuthScaffold.tsx`:

```tsx
import type { PropsWithChildren } from 'react';
import { AppBackground } from './AppBackground';

export function AuthScaffold({ children }: PropsWithChildren) {
  return (
    <main className="relative flex min-h-screen items-center justify-center px-4 py-10">
      <AppBackground />
      {children}
    </main>
  );
}
```

- [ ] **Step 7: Implement shared UI primitives**

Create `web-frontend/src/shared/ui/Card.tsx`:

```tsx
import type { HTMLAttributes } from 'react';
import { cn } from '../utils/cn';

export function Card({ className, ...props }: HTMLAttributes<HTMLDivElement>) {
  return <div className={cn('rounded-2xl border border-white/[0.04] bg-slate-900/30 shadow-2xl shadow-black/20 backdrop-blur-xl', className)} {...props} />;
}
```

Create `web-frontend/src/shared/ui/Button.tsx`:

```tsx
import type { ButtonHTMLAttributes } from 'react';
import { cn } from '../utils/cn';

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'ghost' | 'danger';
}

const variants = {
  primary: 'bg-[#2dd4bf] text-slate-950 hover:bg-[#5eead4]',
  ghost: 'border border-white/10 bg-white/[0.03] text-slate-200 hover:bg-white/[0.08]',
  danger: 'bg-[#f87171] text-slate-950 hover:bg-[#fca5a5]',
};

export function Button({ className, variant = 'primary', ...props }: ButtonProps) {
  return <button className={cn('inline-flex items-center justify-center gap-2 rounded-xl px-4 py-2 text-sm font-semibold uppercase tracking-wider transition duration-150 disabled:cursor-not-allowed disabled:opacity-50', variants[variant], className)} {...props} />;
}
```

Create `web-frontend/src/shared/ui/Input.tsx`:

```tsx
import type { InputHTMLAttributes } from 'react';
import { cn } from '../utils/cn';

export function Input({ className, ...props }: InputHTMLAttributes<HTMLInputElement>) {
  return <input className={cn('w-full rounded-xl border border-slate-700 bg-slate-900/80 px-3 py-2 text-sm text-slate-100 outline-none transition placeholder:text-slate-500 focus:border-[#2dd4bf]', className)} {...props} />;
}
```

Create `web-frontend/src/shared/ui/StatusBadge.tsx`:

```tsx
import type { EngineStatus, InstanceStatus } from '../utils/status';
import { cn } from '../utils/cn';
import { getEngineStatusLabel, getStatusLabel } from '../utils/status';

type Status = InstanceStatus | EngineStatus;

const colors: Record<Status, string> = {
  running: 'bg-[#34d399]/10 text-[#34d399]',
  stopped: 'bg-slate-500/10 text-slate-400',
  error: 'bg-[#f87171]/10 text-[#f87171]',
  paused: 'bg-[#fbbf24]/10 text-[#fbbf24]',
  halted: 'bg-[#f87171]/10 text-[#f87171]',
};

export function StatusBadge({ status }: { status: Status }) {
  const label = status === 'paused' || status === 'halted' ? getEngineStatusLabel(status) : getStatusLabel(status as InstanceStatus);
  return (
    <span className={cn('inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-xs font-medium', colors[status])}>
      <span className="h-1.5 w-1.5 rounded-full bg-current" />
      {label}
    </span>
  );
}
```

Create `web-frontend/src/shared/ui/Tabs.tsx`:

```tsx
import type { ReactNode } from 'react';
import { cn } from '../utils/cn';

export interface TabItem<T extends string> {
  value: T;
  label: string;
}

export function Tabs<T extends string>({ items, value, onChange }: { items: TabItem<T>[]; value: T; onChange: (value: T) => void }) {
  return (
    <div className="inline-flex rounded-xl border border-white/10 bg-white/[0.03] p-1">
      {items.map((item) => (
        <button
          key={item.value}
          type="button"
          onClick={() => onChange(item.value)}
          className={cn('rounded-lg px-3 py-1.5 text-sm transition', value === item.value ? 'bg-[#2dd4bf]/10 text-[#2dd4bf]' : 'text-slate-400 hover:text-slate-200')}
        >
          {item.label}
        </button>
      ))}
    </div>
  );
}
```

Create `web-frontend/src/shared/ui/Skeleton.tsx`:

```tsx
import { cn } from '../utils/cn';

export function Skeleton({ className }: { className?: string }) {
  return <div className={cn('animate-pulse rounded-xl bg-slate-800/40', className)} />;
}

export function CardSkeleton() {
  return <Skeleton className="h-40" />;
}

export function PnLChartSkeleton() {
  return <Skeleton className="h-80" />;
}

export function TableSkeleton() {
  return <Skeleton className="h-64" />;
}
```

Create `web-frontend/src/shared/ui/ConfirmInline.tsx`:

```tsx
import { useState } from 'react';
import { Button } from './Button';

export function ConfirmInline({ label, confirmLabel, onConfirm }: { label: string; confirmLabel: string; onConfirm: () => void }) {
  const [confirming, setConfirming] = useState(false);
  if (!confirming) {
    return <Button type="button" variant="ghost" onClick={() => setConfirming(true)}>{label}</Button>;
  }
  return (
    <div className="flex items-center gap-2">
      <Button type="button" variant="danger" onClick={onConfirm}>{confirmLabel}</Button>
      <Button type="button" variant="ghost" onClick={() => setConfirming(false)}>取消</Button>
    </div>
  );
}
```

- [ ] **Step 8: Run build**

Run:

```bash
cd web-frontend && npm run build
```

Expected: build succeeds.

- [ ] **Step 9: Commit providers and shared UI**

```bash
git add web-frontend/src/app web-frontend/src/shared/ui web-frontend/src/stores web-frontend/src/i18n/I18nProvider.tsx
git commit -m "feat: add frontend providers and shared ui"
```

---

## Task 6: Add AppShell, router, route gates, and auth pages

**Files:**
- Create: `web-frontend/src/app/router.tsx`
- Create: `web-frontend/src/app/App.tsx`
- Create: `web-frontend/src/app/AppShell.tsx`
- Create: `web-frontend/src/app/router.test.tsx`
- Create: `web-frontend/src/features/auth/LoginPage.tsx`
- Create: `web-frontend/src/features/auth/RegisterPage.tsx`
- Modify: `web-frontend/src/main.tsx`

- [ ] **Step 1: Write route smoke test**

Create `web-frontend/src/app/router.test.tsx`:

```tsx
import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { MemoryRouter } from 'react-router-dom';
import { AppRoutes } from './router';
import { I18nProvider } from '../i18n/I18nProvider';

describe('router', () => {
  it('renders login route', () => {
    render(
      <I18nProvider>
        <MemoryRouter initialEntries={["/login"]}>
          <AppRoutes />
        </MemoryRouter>
      </I18nProvider>,
    );
    expect(screen.getByRole('button', { name: /登录/i })).toBeInTheDocument();
  });
});
```

- [ ] **Step 2: Run route test and confirm failure**

Run:

```bash
cd web-frontend && npm run test -- --run src/app/router.test.tsx
```

Expected: FAIL because routes and auth pages do not exist yet.

- [ ] **Step 3: Implement login page**

Create `web-frontend/src/features/auth/LoginPage.tsx`:

```tsx
import { Activity, Loader2 } from 'lucide-react';
import { FormEvent, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { AuthScaffold } from '../../app/AuthScaffold';
import { login } from '../../shared/services/auth';
import { Button } from '../../shared/ui/Button';
import { Card } from '../../shared/ui/Card';
import { Input } from '../../shared/ui/Input';
import { useAuthStore } from '../../stores/authStore';

export function LoginPage() {
  const navigate = useNavigate();
  const saveLogin = useAuthStore((state) => state.login);
  const [email, setEmail] = useState('demo@quantsaas.local');
  const [password, setPassword] = useState('demo-password');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  async function onSubmit(event: FormEvent) {
    event.preventDefault();
    setError('');
    setLoading(true);
    try {
      const response = await login(email, password);
      saveLogin(response.token, response.user);
      navigate('/');
    } catch (err) {
      setError(err instanceof Error ? err.message : '登录失败，请稍后重试');
    } finally {
      setLoading(false);
    }
  }

  return (
    <AuthScaffold>
      <Card className="w-full max-w-[400px] border-white/10 bg-slate-900/60 p-8">
        <div className="mb-8 text-center">
          <div className="mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-2xl bg-[#ff8c6b]/10 text-[#ff8c6b] shadow-[0_0_40px_rgba(255,140,107,0.35)]">
            <Activity />
          </div>
          <h1 className="text-2xl font-bold text-slate-200">QuantSaaS</h1>
          <p className="mt-2 text-sm text-slate-400">全天候智能量化管理工具</p>
        </div>
        <form className="space-y-4" onSubmit={onSubmit}>
          <Input type="email" value={email} disabled={loading} onChange={(event) => setEmail(event.target.value)} placeholder="邮箱" />
          <Input type="password" value={password} disabled={loading} onChange={(event) => setPassword(event.target.value)} placeholder="密码" />
          <Button className="w-full" disabled={loading}>
            {loading && <Loader2 className="h-4 w-4 animate-spin" />}
            登录
          </Button>
          {error && <p className="text-sm text-[#f87171]">{error}</p>}
        </form>
        <p className="mt-6 text-center text-sm text-slate-400">
          没有账号？ <Link className="text-[#2dd4bf]" to="/register">注册</Link>
        </p>
      </Card>
    </AuthScaffold>
  );
}
```

- [ ] **Step 4: Implement register page**

Create `web-frontend/src/features/auth/RegisterPage.tsx` with the same layout and password confirmation:

```tsx
import { Activity, Loader2 } from 'lucide-react';
import { FormEvent, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { AuthScaffold } from '../../app/AuthScaffold';
import { register } from '../../shared/services/auth';
import { Button } from '../../shared/ui/Button';
import { Card } from '../../shared/ui/Card';
import { Input } from '../../shared/ui/Input';
import { useAuthStore } from '../../stores/authStore';

export function RegisterPage() {
  const navigate = useNavigate();
  const saveLogin = useAuthStore((state) => state.login);
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  async function onSubmit(event: FormEvent) {
    event.preventDefault();
    if (password !== confirmPassword) {
      setError('两次输入的密码不一致');
      return;
    }
    setError('');
    setLoading(true);
    try {
      const response = await register(email, password);
      saveLogin(response.token, response.user);
      navigate('/');
    } catch (err) {
      setError(err instanceof Error ? err.message : '注册失败，请稍后重试');
    } finally {
      setLoading(false);
    }
  }

  return (
    <AuthScaffold>
      <Card className="w-full max-w-[400px] border-white/10 bg-slate-900/60 p-8">
        <div className="mb-8 text-center">
          <div className="mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-2xl bg-[#ff8c6b]/10 text-[#ff8c6b] shadow-[0_0_40px_rgba(255,140,107,0.35)]"><Activity /></div>
          <h1 className="text-2xl font-bold text-slate-200">QuantSaaS</h1>
          <p className="mt-2 text-sm text-slate-400">创建你的智能量化账户</p>
        </div>
        <form className="space-y-4" onSubmit={onSubmit}>
          <Input type="email" value={email} disabled={loading} onChange={(event) => setEmail(event.target.value)} placeholder="邮箱" />
          <Input type="password" value={password} disabled={loading} onChange={(event) => setPassword(event.target.value)} placeholder="密码" />
          <Input type="password" value={confirmPassword} disabled={loading} onChange={(event) => setConfirmPassword(event.target.value)} placeholder="确认密码" />
          <Button className="w-full" disabled={loading}>{loading && <Loader2 className="h-4 w-4 animate-spin" />}注册</Button>
          {error && <p className="text-sm text-[#f87171]">{error}</p>}
        </form>
        <p className="mt-6 text-center text-sm text-slate-400">已有账号？ <Link className="text-[#2dd4bf]" to="/login">登录</Link></p>
      </Card>
    </AuthScaffold>
  );
}
```

- [ ] **Step 5: Implement AppShell**

Create `web-frontend/src/app/AppShell.tsx` with sidebar, topbar, and outlet:

```tsx
import { LogOut } from 'lucide-react';
import { NavLink, Outlet, useNavigate } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { AppBackground } from './AppBackground';
import { brandIcon: BrandIcon, navItems } from '../shared/config/navigation';
import { hasFeature } from '../shared/config/features';
import { getSystemStatus } from '../shared/services/system';
import { Button } from '../shared/ui/Button';
import { StatusBadge } from '../shared/ui/StatusBadge';
import { cn } from '../shared/utils/cn';
import { formatCompactDate } from '../shared/utils/format';
import { useAuthStore } from '../stores/authStore';
import { useI18n } from '../i18n/I18nProvider';

export function AppShell() {
  const navigate = useNavigate();
  const { t } = useI18n();
  const user = useAuthStore((state) => state.user);
  const logout = useAuthStore((state) => state.logout);
  const { data: status } = useQuery({ queryKey: ['system-status'], queryFn: getSystemStatus, refetchInterval: 30_000 });
  const role = user?.role ?? 'lab';
  const visibleItems = navItems.filter((item) => !item.feature || hasFeature(item.feature, role));

  return (
    <div className="relative flex h-screen overflow-hidden text-slate-200">
      <AppBackground />
      <aside className="flex h-screen w-16 flex-col border-r-2 border-[#0a0f1c] bg-[#020617]/40 backdrop-blur-xl lg:w-64">
        <div className="flex h-16 items-center gap-3 px-4">
          <BrandIcon className="h-7 w-7 text-[#ff8c6b] drop-shadow-[0_0_18px_rgba(255,140,107,0.65)]" />
          <span className="hidden text-lg font-bold tracking-wide text-slate-100 lg:inline">QuantSaaS</span>
        </div>
        <nav className="flex flex-1 flex-col gap-1 px-2 py-4">
          {visibleItems.filter((item) => item.placement === 'main').map((item) => (
            <NavLink key={item.to} to={item.to} end={item.end} className={({ isActive }) => cn('flex items-center gap-3 rounded-xl border px-3 py-2 text-sm transition', isActive ? 'border-[#2dd4bf]/10 bg-[#2dd4bf]/[0.06] text-[#2dd4bf]' : 'border-transparent text-slate-500 hover:text-slate-200')}>
              <item.icon className="h-5 w-5" />
              <span className="hidden lg:inline">{t(item.labelKey)}</span>
            </NavLink>
          ))}
        </nav>
        <div className="px-2 pb-4">
          {visibleItems.filter((item) => item.placement === 'footer').map((item) => (
            <NavLink key={item.to} to={item.to} className={({ isActive }) => cn('flex items-center gap-3 rounded-xl border px-3 py-2 text-sm transition', isActive ? 'border-[#2dd4bf]/10 bg-[#2dd4bf]/[0.06] text-[#2dd4bf]' : 'border-transparent text-slate-500 hover:text-slate-200')}>
              <item.icon className="h-5 w-5" />
              <span className="hidden lg:inline">{t(item.labelKey)}</span>
            </NavLink>
          ))}
        </div>
      </aside>
      <div className="flex min-w-0 flex-1 flex-col">
        <header className="flex h-16 items-center justify-end gap-3 border-b border-white/[0.04] bg-[#020617]/35 px-4 backdrop-blur-xl">
          {status && <span className="hidden text-xs text-slate-500 md:inline">最后心跳 {formatCompactDate(status.lastHeartbeatAt)}</span>}
          {status && <StatusBadge status={status.engineStatus} />}
          <span className={cn('rounded-full px-2.5 py-1 text-xs', status?.agentOnline ? 'bg-[#34d399]/10 text-[#34d399]' : 'bg-slate-500/10 text-slate-400')}>{status?.agentOnline ? '执行端在线' : '执行端离线'}</span>
          <span className="hidden text-sm text-slate-400 md:inline">{user?.email}</span>
          <Button variant="ghost" onClick={() => { logout(); navigate('/login'); }}><LogOut className="h-4 w-4" />退出</Button>
        </header>
        <main className="custom-scrollbar min-h-0 flex-1 overflow-y-auto p-4 lg:p-6">
          <div className="mx-auto max-w-[1800px]"><Outlet /></div>
        </main>
      </div>
    </div>
  );
}
```

- [ ] **Step 6: Implement router**

Create `web-frontend/src/app/router.tsx`:

```tsx
import { Navigate, Route, Routes } from 'react-router-dom';
import { AppShell } from './AppShell';
import { useAuthStore } from '../stores/authStore';
import { hasFeature, type AppFeature } from '../shared/config/features';
import { LoginPage } from '../features/auth/LoginPage';
import { RegisterPage } from '../features/auth/RegisterPage';
import { DashboardPage } from '../features/dashboard/DashboardPage';
import { TemplatesPage } from '../features/strategies/TemplatesPage';
import { InstanceListPage } from '../features/strategies/InstanceListPage';
import { InstanceCreatePage } from '../features/strategies/InstanceCreatePage';
import { EvolutionPage } from '../features/evolution/EvolutionPage';
import { AgentsPage } from '../features/agents/AgentsPage';
import { BacktestingPage } from '../features/backtesting/BacktestingPage';
import { SettingsPage } from '../features/settings/SettingsPage';

function AuthGate() {
  const token = useAuthStore((state) => state.token);
  const loading = useAuthStore((state) => state.loading);
  if (loading) return <div className="p-8 text-slate-400">加载中</div>;
  if (!token) return <Navigate to="/login" replace />;
  return <AppShell />;
}

function FeatureGate({ feature, children }: { feature: AppFeature; children: JSX.Element }) {
  const user = useAuthStore((state) => state.user);
  if (!hasFeature(feature, user?.role ?? 'lab')) return <Navigate to="/" replace />;
  return children;
}

export function AppRoutes() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route path="/register" element={<RegisterPage />} />
      <Route element={<AuthGate />}>
        <Route index element={<DashboardPage />} />
        <Route path="templates" element={<FeatureGate feature="strategies"><TemplatesPage /></FeatureGate>} />
        <Route path="instances" element={<FeatureGate feature="strategies"><InstanceListPage /></FeatureGate>} />
        <Route path="instances/new" element={<FeatureGate feature="strategies"><InstanceCreatePage /></FeatureGate>} />
        <Route path="evolution" element={<FeatureGate feature="strategies"><EvolutionPage /></FeatureGate>} />
        <Route path="agents" element={<FeatureGate feature="agents"><AgentsPage /></FeatureGate>} />
        <Route path="backtesting" element={<FeatureGate feature="backtesting"><BacktestingPage /></FeatureGate>} />
        <Route path="settings" element={<FeatureGate feature="settings"><SettingsPage /></FeatureGate>} />
      </Route>
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}
```

- [ ] **Step 7: Add temporary page exports for routes**

Before final feature pages exist, create minimal files with the correct exported component names so the router builds. Each file should return a `<div>` with the page title. These files are replaced in later tasks:

```tsx
export function DashboardPage() { return <div>总览</div>; }
```

Create equivalent minimal exports for `TemplatesPage`, `InstanceListPage`, `InstanceCreatePage`, `EvolutionPage`, `AgentsPage`, `BacktestingPage`, and `SettingsPage`.

- [ ] **Step 8: Implement App and main entry**

Create `web-frontend/src/app/App.tsx`:

```tsx
import { AppProviders } from './providers';
import { AppRoutes } from './router';

export function App() {
  return (
    <AppProviders>
      <AppRoutes />
    </AppProviders>
  );
}
```

Replace `web-frontend/src/main.tsx`:

```tsx
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import './index.css';
import { App } from './app/App';

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
```

- [ ] **Step 9: Run route test and build**

Run:

```bash
cd web-frontend && npm run test -- --run src/app/router.test.tsx && npm run build
```

Expected: test PASS and build succeeds.

- [ ] **Step 10: Commit shell and auth pages**

```bash
git add web-frontend/src/app web-frontend/src/features web-frontend/src/main.tsx
git commit -m "feat: add app shell routing and auth pages"
```

---

## Task 7: Build Dashboard page

**Files:**
- Modify: `web-frontend/src/features/dashboard/DashboardPage.tsx`
- Create: `web-frontend/src/features/dashboard/components/InstanceSelector.tsx`
- Create: `web-frontend/src/features/dashboard/components/StrategyOverviewCard.tsx`
- Create: `web-frontend/src/features/dashboard/components/PnLChart.tsx`
- Create: `web-frontend/src/features/dashboard/components/StrategyJourneyCard.tsx`

- [ ] **Step 1: Implement dashboard components**

Create `InstanceSelector.tsx`:

```tsx
import { Link } from 'react-router-dom';
import type { StrategyInstance } from '../../../shared/types/domain';
import { Button } from '../../../shared/ui/Button';
import { Card } from '../../../shared/ui/Card';
import { StatusBadge } from '../../../shared/ui/StatusBadge';
import { cn } from '../../../shared/utils/cn';
import { formatMoney } from '../../../shared/utils/format';

export function InstanceSelector({ instances, selectedId, onSelect, onToggle }: { instances: StrategyInstance[]; selectedId?: string; onSelect: (id: string) => void; onToggle: (instance: StrategyInstance) => void }) {
  return (
    <Card className="p-4">
      <div className="mb-4 flex items-center justify-between">
        <h2 className="font-semibold text-slate-100">策略实例</h2>
        <Link className="text-sm text-[#2dd4bf]" to="/instances/new">新建实例</Link>
      </div>
      <div className="space-y-3">
        {instances.map((instance) => (
          <button key={instance.id} type="button" onClick={() => onSelect(instance.id)} className={cn('w-full rounded-xl border border-white/[0.04] bg-white/[0.02] p-3 text-left transition hover:bg-white/[0.05]', selectedId === instance.id && 'border-l-4 border-l-[#2dd4bf] bg-[#2dd4bf]/[0.04]')}>
            <div className="flex items-center justify-between gap-2"><span className="font-medium text-slate-100">{instance.name}</span><StatusBadge status={instance.status} /></div>
            <div className="mt-2 flex items-center justify-between text-xs text-slate-500"><span>{instance.symbol}</span><span className="font-mono">{formatMoney(instance.totalAssets)}</span></div>
            <Button className="mt-3 w-full" variant="ghost" onClick={(event) => { event.stopPropagation(); onToggle(instance); }}>{instance.status === 'running' ? '暂停' : '启动'}</Button>
          </button>
        ))}
      </div>
    </Card>
  );
}
```

Create `StrategyOverviewCard.tsx`:

```tsx
import type { StrategyInstance } from '../../../shared/types/domain';
import { Card } from '../../../shared/ui/Card';
import { StatusBadge } from '../../../shared/ui/StatusBadge';
import { formatAsset, formatCompactDate, formatMoney } from '../../../shared/utils/format';

export function StrategyOverviewCard({ instance }: { instance: StrategyInstance }) {
  const rows = [
    ['长期持仓', formatAsset(instance.longTermPosition, instance.symbol.split('/')[0])],
    ['活跃仓位', formatAsset(instance.activePosition, instance.symbol.split('/')[0])],
    ['可用资金', formatMoney(instance.availableFunds)],
    ['封存资产', formatAsset(instance.sealedAssets, instance.symbol.split('/')[0])],
  ];

  return (
    <Card className="p-5 lg:col-span-2">
      <div className="mb-6 flex items-start justify-between gap-4">
        <div><p className="text-sm text-slate-500">总资产</p><p className="mt-2 font-mono text-3xl font-semibold text-slate-100">{formatMoney(instance.totalAssets)}</p></div>
        <StatusBadge status={instance.status} />
      </div>
      <div className="grid gap-3 sm:grid-cols-2">
        {rows.map(([label, value]) => <div key={label} className="rounded-xl bg-white/[0.03] p-3"><p className="text-xs text-slate-500">{label}</p><p className="mt-1 font-mono text-sm text-slate-200">{value}</p></div>)}
      </div>
      <p className="mt-4 text-xs text-slate-500">最后策略决策：{formatCompactDate(instance.lastDecisionAt)}</p>
    </Card>
  );
}
```

Create `PnLChart.tsx`:

```tsx
import { Area, AreaChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import type { EquitySnapshot } from '../../../shared/types/domain';
import { Card } from '../../../shared/ui/Card';
import { Tabs } from '../../../shared/ui/Tabs';
import { formatCompactDate, formatMoney } from '../../../shared/utils/format';

export function PnLChart({ data, range, onRangeChange }: { data: EquitySnapshot[]; range: '7d' | '30d' | '90d'; onRangeChange: (range: '7d' | '30d' | '90d') => void }) {
  return (
    <Card className="p-5 lg:col-span-3">
      <div className="mb-4 flex items-center justify-between gap-4"><h2 className="font-semibold text-slate-100">净值曲线</h2><Tabs value={range} onChange={onRangeChange} items={[{ value: '7d', label: '7天' }, { value: '30d', label: '30天' }, { value: '90d', label: '90天' }]} /></div>
      <div className="h-80">
        <ResponsiveContainer width="100%" height="100%">
          <AreaChart data={data} margin={{ left: 8, right: 8, top: 12, bottom: 0 }}>
            <defs><linearGradient id="equity" x1="0" y1="0" x2="0" y2="1"><stop offset="5%" stopColor="#2dd4bf" stopOpacity={0.35} /><stop offset="95%" stopColor="#2dd4bf" stopOpacity={0} /></linearGradient></defs>
            <CartesianGrid stroke="rgba(148,163,184,0.12)" vertical={false} />
            <XAxis dataKey="time" tickFormatter={formatCompactDate} tick={{ fill: '#64748b', fontSize: 11 }} axisLine={false} tickLine={false} />
            <YAxis tickFormatter={(value) => `${Math.round(Number(value) / 1000)}k`} tick={{ fill: '#64748b', fontSize: 11 }} axisLine={false} tickLine={false} />
            <Tooltip contentStyle={{ background: '#020617', border: '1px solid rgba(255,255,255,0.08)', borderRadius: 12 }} formatter={(value) => formatMoney(Number(value))} labelFormatter={formatCompactDate} />
            <Area type="monotone" dataKey="totalAssets" stroke="#2dd4bf" fill="url(#equity)" strokeWidth={2} />
          </AreaChart>
        </ResponsiveContainer>
      </div>
    </Card>
  );
}
```

Create `StrategyJourneyCard.tsx`:

```tsx
import type { StrategyInstance } from '../../../shared/types/domain';
import { Card } from '../../../shared/ui/Card';
import { formatRelativeDays } from '../../../shared/utils/format';

export function StrategyJourneyCard({ instance }: { instance: StrategyInstance }) {
  const items = [
    ['首次运行', formatRelativeDays(instance.createdAt)],
    ['累计策略决策', `${instance.decisionCount} 次`],
    ['本月成交', `${instance.monthlyTrades} 次`],
  ];
  return (
    <Card className="p-5 lg:col-span-1">
      <h2 className="font-semibold text-slate-100">策略旅程</h2>
      <div className="mt-4 space-y-3">
        {items.map(([label, value]) => <div key={label} className="rounded-xl bg-white/[0.03] p-3"><p className="text-xs text-slate-500">{label}</p><p className="mt-1 font-mono text-sm text-slate-200">{value}</p></div>)}
      </div>
    </Card>
  );
}
```

- [ ] **Step 2: Implement DashboardPage**

Replace `DashboardPage.tsx`:

```tsx
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useMemo, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { getEquitySnapshots } from '../../shared/services/dashboard';
import { listInstances, startInstance, stopInstance } from '../../shared/services/instances';
import type { StrategyInstance } from '../../shared/types/domain';
import { PnLChartSkeleton } from '../../shared/ui/Skeleton';
import { InstanceSelector } from './components/InstanceSelector';
import { PnLChart } from './components/PnLChart';
import { StrategyJourneyCard } from './components/StrategyJourneyCard';
import { StrategyOverviewCard } from './components/StrategyOverviewCard';

export function DashboardPage() {
  const queryClient = useQueryClient();
  const [params, setParams] = useSearchParams();
  const [range, setRange] = useState<'7d' | '30d' | '90d'>('30d');
  const { data: instances = [] } = useQuery({ queryKey: ['instances'], queryFn: listInstances, refetchInterval: 60_000 });
  const selectedId = params.get('instance') ?? instances[0]?.id;
  const selected = useMemo(() => instances.find((item) => item.id === selectedId) ?? instances[0], [instances, selectedId]);
  const { data: snapshots = [], isLoading: chartLoading } = useQuery({ queryKey: ['equity', selected?.id, range], queryFn: () => getEquitySnapshots(selected!.id, range), enabled: Boolean(selected), refetchInterval: 60_000 });
  const toggleMutation = useMutation({ mutationFn: (instance: StrategyInstance) => instance.status === 'running' ? stopInstance(instance.id) : startInstance(instance.id), onSuccess: () => queryClient.invalidateQueries({ queryKey: ['instances'] }) });

  if (!selected) return <div className="text-slate-400">还没有策略实例，请先创建一个实例。</div>;

  return (
    <div className="space-y-6">
      <div><p className="text-sm text-slate-500">欢迎回来</p><h1 className="text-3xl font-bold text-slate-100">账户总览</h1></div>
      <div className="grid gap-4 lg:grid-cols-[360px_minmax(0,1fr)]">
        <InstanceSelector instances={instances} selectedId={selected.id} onSelect={(id) => setParams({ instance: id })} onToggle={(instance) => toggleMutation.mutate(instance)} />
        <div className="qs-bento-grid">
          <StrategyOverviewCard instance={selected} />
          {chartLoading ? <div className="lg:col-span-3"><PnLChartSkeleton /></div> : <PnLChart data={snapshots} range={range} onRangeChange={setRange} />}
          <StrategyJourneyCard instance={selected} />
        </div>
      </div>
    </div>
  );
}
```

- [ ] **Step 3: Build dashboard**

Run:

```bash
cd web-frontend && npm run build
```

Expected: build succeeds.

- [ ] **Step 4: Commit dashboard**

```bash
git add web-frontend/src/features/dashboard
git commit -m "feat: build dashboard page"
```

---

## Task 8: Build strategy templates and instance management pages

**Files:**
- Modify: `web-frontend/src/features/strategies/TemplatesPage.tsx`
- Modify: `web-frontend/src/features/strategies/InstanceListPage.tsx`
- Modify: `web-frontend/src/features/strategies/InstanceCreatePage.tsx`

- [ ] **Step 1: Implement TemplatesPage**

Replace `TemplatesPage.tsx`:

```tsx
import { Link } from 'react-router-dom';
import { strategyCatalog } from '../../shared/config/strategyCatalog';
import { Button } from '../../shared/ui/Button';
import { Card } from '../../shared/ui/Card';

export function TemplatesPage() {
  return (
    <div className="space-y-6">
      <div><p className="text-sm text-slate-500">策略模板目录</p><h1 className="text-3xl font-bold text-slate-100">选择你的量化策略</h1></div>
      <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        {strategyCatalog.map((template) => (
          <Card key={template.id} className="overflow-hidden p-5" style={{ borderTop: `3px solid ${template.color}` }}>
            <div className="mb-4 flex items-center justify-between"><h2 className="text-lg font-semibold text-slate-100">{template.name}</h2>{template.supportsOptimization && <span className="rounded-full bg-[#2dd4bf]/10 px-2.5 py-1 text-xs text-[#2dd4bf]">支持参数优化</span>}</div>
            <p className="min-h-12 text-sm leading-6 text-slate-400">{template.description}</p>
            <div className="mt-4 space-y-2 text-sm text-slate-500"><p>市场：{template.markets.join(' / ')}</p><p>交易所：{template.exchange}</p></div>
            <Link to={`/instances/new?template=${template.id}`}><Button className="mt-5 w-full">创建实例</Button></Link>
          </Card>
        ))}
      </div>
    </div>
  );
}
```

- [ ] **Step 2: Implement InstanceListPage**

Replace `InstanceListPage.tsx`:

```tsx
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Gauge, Trash2 } from 'lucide-react';
import { Link } from 'react-router-dom';
import { deleteInstance, listInstances } from '../../shared/services/instances';
import { Button } from '../../shared/ui/Button';
import { Card } from '../../shared/ui/Card';
import { ConfirmInline } from '../../shared/ui/ConfirmInline';
import { StatusBadge } from '../../shared/ui/StatusBadge';
import { formatMoney, formatRelativeDays } from '../../shared/utils/format';

export function InstanceListPage() {
  const queryClient = useQueryClient();
  const { data: instances = [] } = useQuery({ queryKey: ['instances'], queryFn: listInstances });
  const deleteMutation = useMutation({ mutationFn: deleteInstance, onSuccess: () => queryClient.invalidateQueries({ queryKey: ['instances'] }) });

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between gap-4"><div><p className="text-sm text-slate-500">实例管理</p><h1 className="text-3xl font-bold text-slate-100">所有策略实例</h1></div><Link to="/instances/new"><Button>创建新实例</Button></Link></div>
      <Card className="divide-y divide-white/[0.04] overflow-hidden">
        {instances.map((instance) => (
          <div key={instance.id} className="grid gap-4 p-4 lg:grid-cols-[1.6fr_120px_160px_120px_280px] lg:items-center">
            <div><p className="font-medium text-slate-100">{instance.name}</p><p className="mt-1 text-sm text-slate-500">{instance.templateName} · {instance.symbol}</p></div>
            <StatusBadge status={instance.status} />
            <p className="font-mono text-sm text-slate-200">{formatMoney(instance.totalAssets)}</p>
            <p className="text-sm text-slate-500">{formatRelativeDays(instance.createdAt)}</p>
            <div className="flex flex-wrap items-center gap-2"><Link to={`/?instance=${instance.id}`}><Button variant="ghost"><Gauge className="h-4 w-4" />总览</Button></Link><Link to={`/evolution?instance=${instance.id}`}><Button variant="ghost">参数优化</Button></Link><ConfirmInline label="删除" confirmLabel="确认删除" onConfirm={() => deleteMutation.mutate(instance.id)} /></div>
          </div>
        ))}
        {instances.length === 0 && <div className="p-6 text-slate-400">还没有实例。</div>}
      </Card>
    </div>
  );
}
```

- [ ] **Step 3: Implement InstanceCreatePage**

Replace `InstanceCreatePage.tsx`:

```tsx
import { useMutation } from '@tanstack/react-query';
import { FormEvent, useMemo, useState } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { strategyCatalog } from '../../shared/config/strategyCatalog';
import { createInstance } from '../../shared/services/instances';
import { Button } from '../../shared/ui/Button';
import { Card } from '../../shared/ui/Card';
import { Input } from '../../shared/ui/Input';
import { cn } from '../../shared/utils/cn';

export function InstanceCreatePage() {
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const initialTemplate = params.get('template') ?? strategyCatalog[0].id;
  const [step, setStep] = useState(1);
  const [templateId, setTemplateId] = useState(initialTemplate);
  const [name, setName] = useState('我的量化实例');
  const [initialCapital, setInitialCapital] = useState(50_000);
  const [monthlyContribution, setMonthlyContribution] = useState(2_000);
  const [sealedAssets, setSealedAssets] = useState(0);
  const [riskPreference, setRiskPreference] = useState(0.25);
  const selected = useMemo(() => strategyCatalog.find((item) => item.id === templateId)!, [templateId]);
  const mutation = useMutation({ mutationFn: createInstance, onSuccess: (instance) => navigate(`/?instance=${instance.id}`, { state: { notice: '实例创建成功' } }) });

  function onSubmit(event: FormEvent) {
    event.preventDefault();
    mutation.mutate({ name, templateId, symbol: selected.markets[0], initialCapital, monthlyContribution, sealedAssets, riskPreference });
  }

  return (
    <div className="space-y-6">
      <div><p className="text-sm text-slate-500">创建实例</p><h1 className="text-3xl font-bold text-slate-100">配置新的策略实例</h1></div>
      {step === 1 ? (
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {strategyCatalog.map((template) => <button key={template.id} type="button" onClick={() => setTemplateId(template.id)} className={cn('rounded-2xl border border-white/[0.04] bg-slate-900/30 p-5 text-left backdrop-blur-xl', templateId === template.id && 'border-[#2dd4bf]/30 bg-[#2dd4bf]/[0.05]')}><h2 className="font-semibold text-slate-100">{template.name}</h2><p className="mt-3 text-sm leading-6 text-slate-400">{template.description}</p><p className="mt-4 text-sm text-slate-500">{template.markets[0]}</p></button>)}
          <div className="md:col-span-2 xl:col-span-3"><Button onClick={() => setStep(2)}>下一步</Button></div>
        </div>
      ) : (
        <Card className="max-w-2xl p-5">
          <form className="space-y-4" onSubmit={onSubmit}>
            <label className="block text-sm text-slate-400">实例名称<Input className="mt-2" value={name} onChange={(event) => setName(event.target.value)} /></label>
            <label className="block text-sm text-slate-400">初始资金配额（USDT）<Input className="mt-2" type="number" value={initialCapital} onChange={(event) => setInitialCapital(Number(event.target.value))} /></label>
            <label className="block text-sm text-slate-400">月度注资金额（USDT）<Input className="mt-2" type="number" value={monthlyContribution} onChange={(event) => setMonthlyContribution(Number(event.target.value))} /></label>
            <label className="block text-sm text-slate-400">封存资产量<Input className="mt-2" type="number" value={sealedAssets} onChange={(event) => setSealedAssets(Number(event.target.value))} /></label>
            <label className="block text-sm text-slate-400">风险偏好：{Math.round(riskPreference * 100)}%<input className="mt-2 w-full accent-[#2dd4bf]" type="range" min="0.1" max="0.5" step="0.01" value={riskPreference} onChange={(event) => setRiskPreference(Number(event.target.value))} /></label>
            <div className="flex gap-3"><Button type="button" variant="ghost" onClick={() => setStep(1)}>上一步</Button><Button disabled={mutation.isPending}>{mutation.isPending ? '创建中' : '创建实例'}</Button></div>
          </form>
        </Card>
      )}
    </div>
  );
}
```

- [ ] **Step 4: Build strategy pages**

Run:

```bash
cd web-frontend && npm run build
```

Expected: build succeeds.

- [ ] **Step 5: Commit strategy pages**

```bash
git add web-frontend/src/features/strategies
git commit -m "feat: add strategy and instance pages"
```

---

## Task 9: Build optimization lab page

**Files:**
- Modify: `web-frontend/src/features/evolution/EvolutionPage.tsx`
- Create: `web-frontend/src/features/evolution/components/EvolutionPanel.tsx`
- Create: `web-frontend/src/features/evolution/components/GenomeLibrary.tsx`

- [ ] **Step 1: Implement EvolutionPanel**

Create `EvolutionPanel.tsx`:

```tsx
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { FormEvent, useState } from 'react';
import { startOptimization } from '../../../shared/services/evolution';
import type { OptimizationTask, StrategyInstance } from '../../../shared/types/domain';
import { Button } from '../../../shared/ui/Button';
import { Card } from '../../../shared/ui/Card';
import { Input } from '../../../shared/ui/Input';
import { formatPercent } from '../../../shared/utils/format';

export function EvolutionPanel({ instance, runningTask }: { instance?: StrategyInstance; runningTask?: OptimizationTask }) {
  const queryClient = useQueryClient();
  const [open, setOpen] = useState(false);
  const [populationSize, setPopulationSize] = useState(300);
  const [maxGenerations, setMaxGenerations] = useState(25);
  const [spawnMode, setSpawnMode] = useState<'inherit' | 'random_once' | 'manual'>('inherit');
  const [manualJson, setManualJson] = useState('');
  const mutation = useMutation({ mutationFn: startOptimization, onSuccess: () => queryClient.invalidateQueries({ queryKey: ['optimization-tasks'] }) });

  function onSubmit(event: FormEvent) {
    event.preventDefault();
    if (!instance) return;
    mutation.mutate({ instanceId: instance.id, populationSize, maxGenerations, spawnMode, manualJson });
  }

  if (runningTask) {
    const progress = Math.round((runningTask.currentGeneration / runningTask.maxGenerations) * 100);
    return (
      <Card className="p-5">
        <div className="flex items-center justify-between"><h2 className="font-semibold text-slate-100">优化任务运行中</h2><span className="font-mono text-sm text-[#2dd4bf]">{progress}%</span></div>
        <div className="mt-4 h-2 rounded-full bg-slate-800"><div className="h-2 rounded-full bg-[#2dd4bf]" style={{ width: `${progress}%` }} /></div>
        <div className="mt-4 grid gap-3 sm:grid-cols-3"><Metric label="当前代数" value={`${runningTask.currentGeneration}/${runningTask.maxGenerations}`} /><Metric label="当前最优评分" value={runningTask.bestScore.toFixed(4)} /><Metric label="最大回撤" value={formatPercent(-runningTask.maxDrawdown)} danger /></div>
        <Button className="mt-4" variant="danger">终止任务</Button>
      </Card>
    );
  }

  return (
    <Card className="p-5">
      {!open ? <Button onClick={() => setOpen(true)}>启动新一轮优化</Button> : (
        <form className="grid gap-4 lg:grid-cols-2" onSubmit={onSubmit}>
          <label className="text-sm text-slate-400">种群大小<Input className="mt-2" type="number" min={10} max={500} value={populationSize} onChange={(event) => setPopulationSize(Number(event.target.value))} /></label>
          <label className="text-sm text-slate-400">最大代数<Input className="mt-2" type="number" min={5} max={50} value={maxGenerations} onChange={(event) => setMaxGenerations(Number(event.target.value))} /></label>
          <label className="text-sm text-slate-400">参数继承方式<select className="mt-2 w-full rounded-xl border border-slate-700 bg-slate-900/80 px-3 py-2 text-sm" value={spawnMode} onChange={(event) => setSpawnMode(event.target.value as typeof spawnMode)}><option value="inherit">继承当前最优</option><option value="random_once">随机探索</option><option value="manual">手动指定</option></select></label>
          {spawnMode === 'manual' && <label className="text-sm text-slate-400 lg:col-span-2">参数 JSON<textarea className="mt-2 min-h-32 w-full rounded-xl border border-slate-700 bg-slate-900/80 p-3 text-sm text-slate-100" value={manualJson} onChange={(event) => setManualJson(event.target.value)} /></label>}
          <div className="flex gap-3 lg:col-span-2"><Button disabled={!instance || mutation.isPending}>{mutation.isPending ? '启动中' : '提交优化任务'}</Button><Button type="button" variant="ghost" onClick={() => setOpen(false)}>取消</Button></div>
        </form>
      )}
    </Card>
  );
}

function Metric({ label, value, danger }: { label: string; value: string; danger?: boolean }) {
  return <div className="rounded-xl bg-white/[0.03] p-3"><p className="text-xs text-slate-500">{label}</p><p className={danger ? 'mt-1 font-mono text-[#f87171]' : 'mt-1 font-mono text-slate-100'}>{value}</p></div>;
}
```

- [ ] **Step 2: Implement GenomeLibrary**

Create `GenomeLibrary.tsx`:

```tsx
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { promoteParameter } from '../../../shared/services/evolution';
import type { ParameterRecord } from '../../../shared/types/domain';
import { Button } from '../../../shared/ui/Button';
import { Card } from '../../../shared/ui/Card';
import { ConfirmInline } from '../../../shared/ui/ConfirmInline';
import { cn } from '../../../shared/utils/cn';
import { formatCompactDate, formatPercent } from '../../../shared/utils/format';

const roleLabels: Record<ParameterRecord['role'], string> = {
  candidate: '候选参数',
  current_best: '当前最优参数',
  archived: '历史归档',
};

export function GenomeLibrary({ records }: { records: ParameterRecord[] }) {
  const queryClient = useQueryClient();
  const mutation = useMutation({ mutationFn: promoteParameter, onSuccess: () => queryClient.invalidateQueries({ queryKey: ['parameter-records'] }) });
  return (
    <div className="grid gap-4 xl:grid-cols-2">
      {records.map((record) => (
        <Card key={record.id} className={cn('p-5', record.role === 'current_best' && 'border-[#2dd4bf]/30')}>
          <div className="flex items-center justify-between gap-4"><span className="rounded-full bg-[#2dd4bf]/10 px-2.5 py-1 text-xs text-[#2dd4bf]">{roleLabels[record.role]}</span><span className="text-xs text-slate-500">{formatCompactDate(record.createdAt)}</span></div>
          <div className="mt-4 grid grid-cols-2 gap-3"><Metric label="综合评分" value={record.scoreTotal.toFixed(4)} /><Metric label="最大回撤" value={formatPercent(-record.maxDrawdown)} danger /><Metric label="6个月" value={record.scores.sixMonths.toFixed(4)} /><Metric label="2年" value={record.scores.twoYears.toFixed(4)} /><Metric label="5年" value={record.scores.fiveYears.toFixed(4)} /><Metric label="全量历史" value={record.scores.fullHistory.toFixed(4)} /></div>
          <div className="mt-4 flex gap-2">{record.role === 'candidate' && <ConfirmInline label="晋升为最优" confirmLabel="确认晋升" onConfirm={() => mutation.mutate(record.id)} />}<Button variant="ghost">查看回测</Button></div>
        </Card>
      ))}
    </div>
  );
}

function Metric({ label, value, danger }: { label: string; value: string; danger?: boolean }) {
  return <div className="rounded-xl bg-white/[0.03] p-3"><p className="text-xs text-slate-500">{label}</p><p className={danger ? 'mt-1 font-mono text-[#f87171]' : 'mt-1 font-mono text-slate-100'}>{value}</p></div>;
}
```

- [ ] **Step 3: Implement EvolutionPage**

Replace `EvolutionPage.tsx`:

```tsx
import { useQuery } from '@tanstack/react-query';
import { useMemo, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { listOptimizationTasks, listParameterRecords } from '../../shared/services/evolution';
import { listInstances } from '../../shared/services/instances';
import { Card } from '../../shared/ui/Card';
import { Tabs } from '../../shared/ui/Tabs';
import { formatCompactDate } from '../../shared/utils/format';
import { EvolutionPanel } from './components/EvolutionPanel';
import { GenomeLibrary } from './components/GenomeLibrary';

export function EvolutionPage() {
  const [params, setParams] = useSearchParams();
  const [tab, setTab] = useState<'optimize' | 'library'>('optimize');
  const { data: instances = [] } = useQuery({ queryKey: ['instances'], queryFn: listInstances });
  const { data: tasks = [] } = useQuery({ queryKey: ['optimization-tasks'], queryFn: listOptimizationTasks, refetchInterval: 5_000 });
  const { data: records = [] } = useQuery({ queryKey: ['parameter-records'], queryFn: listParameterRecords });
  const selectedId = params.get('instance') ?? instances[0]?.id;
  const selected = instances.find((item) => item.id === selectedId) ?? instances[0];
  const runningTask = tasks.find((task) => task.status === 'running' && task.instanceId === selected?.id);
  const currentBest = useMemo(() => records.find((record) => record.role === 'current_best'), [records]);

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4"><div><p className="text-sm text-slate-500">参数优化</p><h1 className="text-3xl font-bold text-slate-100">优化实验室</h1></div><Tabs value={tab} onChange={setTab} items={[{ value: 'optimize', label: '优化' }, { value: 'library', label: '参数库' }]} /></div>
      <select className="rounded-xl border border-slate-700 bg-slate-900/80 px-3 py-2 text-sm" value={selected?.id ?? ''} onChange={(event) => setParams({ instance: event.target.value })}>{instances.map((instance) => <option key={instance.id} value={instance.id}>{instance.name}</option>)}</select>
      {tab === 'optimize' ? <div className="space-y-4"><EvolutionPanel instance={selected} runningTask={runningTask} /><Card className="p-5"><h2 className="mb-4 font-semibold text-slate-100">任务队列</h2><div className="space-y-2">{tasks.map((task) => <div key={task.id} className="flex items-center justify-between rounded-xl bg-white/[0.03] p-3 text-sm"><span>{task.status === 'running' ? '运行中' : task.status === 'completed' ? '已完成' : '异常'}</span><span className="font-mono text-slate-400">{task.bestScore.toFixed(4)}</span><span className="text-slate-500">{formatCompactDate(task.startedAt)}</span></div>)}</div></Card>{currentBest && <GenomeLibrary records={[currentBest]} />}</div> : <GenomeLibrary records={records} />}
    </div>
  );
}
```

- [ ] **Step 4: Build optimization page**

Run:

```bash
cd web-frontend && npm run build
```

Expected: build succeeds.

- [ ] **Step 5: Commit optimization page**

```bash
git add web-frontend/src/features/evolution
git commit -m "feat: build optimization lab page"
```

---

## Task 10: Build agents, backtesting, and settings pages

**Files:**
- Modify: `web-frontend/src/features/agents/AgentsPage.tsx`
- Modify: `web-frontend/src/features/backtesting/BacktestingPage.tsx`
- Modify: `web-frontend/src/features/settings/SettingsPage.tsx`

- [ ] **Step 1: Implement AgentsPage**

Replace `AgentsPage.tsx`:

```tsx
import { useQuery } from '@tanstack/react-query';
import { CheckCircle2, CircleOff } from 'lucide-react';
import { getSystemStatus } from '../../shared/services/system';
import { Card } from '../../shared/ui/Card';
import { formatCompactDate } from '../../shared/utils/format';

export function AgentsPage() {
  const { data: status } = useQuery({ queryKey: ['system-status'], queryFn: getSystemStatus, refetchInterval: 30_000 });
  return (
    <div className="space-y-6">
      <div><p className="text-sm text-slate-500">执行端管理</p><h1 className="text-3xl font-bold text-slate-100">本地执行端</h1></div>
      <Card className="p-6"><div className="flex items-center gap-4">{status?.agentOnline ? <CheckCircle2 className="h-12 w-12 text-[#2dd4bf]" /> : <CircleOff className="h-12 w-12 text-slate-500" />}<div><h2 className="text-xl font-semibold text-slate-100">{status?.agentOnline ? '执行端已连接' : '执行端未连接，交易将暂停'}</h2><p className="mt-1 text-sm text-slate-500">最后心跳：{status ? formatCompactDate(status.lastHeartbeatAt) : '加载中'} · 版本：{status?.agentVersion ?? '未知'}</p></div></div></Card>
      <div className="grid gap-4 md:grid-cols-3">{['下载 LocalAgent 二进制', '创建 config.agent.yaml', '运行 Agent 并确认连接'].map((step, index) => <Card key={step} className="p-5"><p className="text-sm text-[#2dd4bf]">Step {index + 1}</p><h2 className="mt-2 font-semibold text-slate-100">{step}</h2><p className="mt-3 text-sm leading-6 text-slate-400">交易所密钥只保存在你的本地配置文件中，平台页面仅显示配置状态，不展示密钥内容。</p></Card>)}</div>
      <Card className="p-5"><h2 className="font-semibold text-slate-100">API 配置检查</h2><p className="mt-3 text-sm text-slate-400">当前状态：{status?.apiConfigured ? '已配置' : '未配置'}</p></Card>
    </div>
  );
}
```

- [ ] **Step 2: Implement BacktestingPage**

Replace `BacktestingPage.tsx`:

```tsx
import { useMutation, useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { Area, AreaChart, CartesianGrid, Legend, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import { startBacktest } from '../../shared/services/backtests';
import { listInstances } from '../../shared/services/instances';
import { Button } from '../../shared/ui/Button';
import { Card } from '../../shared/ui/Card';
import { formatCompactDate, formatMoney, formatPercent } from '../../shared/utils/format';

export function BacktestingPage() {
  const { data: instances = [] } = useQuery({ queryKey: ['instances'], queryFn: listInstances });
  const [instanceId, setInstanceId] = useState(instances[0]?.id ?? '');
  const [parameterSource, setParameterSource] = useState<'current_best' | 'candidate' | 'custom_json'>('current_best');
  const mutation = useMutation({ mutationFn: startBacktest });
  const result = mutation.data;

  return (
    <div className="space-y-6">
      <div><p className="text-sm text-slate-500">回测分析</p><h1 className="text-3xl font-bold text-slate-100">策略表现复核</h1></div>
      <Card className="p-5"><div className="grid gap-4 md:grid-cols-3"><select className="rounded-xl border border-slate-700 bg-slate-900/80 px-3 py-2 text-sm" value={instanceId} onChange={(event) => setInstanceId(event.target.value)}>{instances.map((instance) => <option key={instance.id} value={instance.id}>{instance.name}</option>)}</select><select className="rounded-xl border border-slate-700 bg-slate-900/80 px-3 py-2 text-sm" value={parameterSource} onChange={(event) => setParameterSource(event.target.value as typeof parameterSource)}><option value="current_best">使用当前最优参数</option><option value="candidate">使用指定候选参数</option><option value="custom_json">自定义 JSON</option></select><Button onClick={() => mutation.mutate({ instanceId, parameterSource })} disabled={!instanceId || mutation.isPending}>{mutation.isPending ? '回测中' : '开始回测'}</Button></div></Card>
      {result && <><div className="grid gap-4 md:grid-cols-4"><Metric label="总收益率" value={formatPercent(result.totalReturn)} /><Metric label="相对被动基准" value={formatPercent(result.alphaToPassive)} /><Metric label="最大回撤" value={formatPercent(-result.maxDrawdown)} danger /><Metric label="稳定性评分" value={result.sharpe.toFixed(2)} /></div><Card className="p-5"><h2 className="mb-4 font-semibold text-slate-100">策略与被动基准对比</h2><div className="h-80"><ResponsiveContainer width="100%" height="100%"><AreaChart data={result.snapshots}><CartesianGrid stroke="rgba(148,163,184,0.12)" vertical={false} /><XAxis dataKey="time" tickFormatter={formatCompactDate} tick={{ fill: '#64748b', fontSize: 11 }} axisLine={false} tickLine={false} /><YAxis tickFormatter={(value) => `${Math.round(Number(value) / 1000)}k`} tick={{ fill: '#64748b', fontSize: 11 }} axisLine={false} tickLine={false} /><Tooltip contentStyle={{ background: '#020617', border: '1px solid rgba(255,255,255,0.08)', borderRadius: 12 }} formatter={(value) => formatMoney(Number(value))} labelFormatter={formatCompactDate} /><Legend /><Area name="策略" type="monotone" dataKey="totalAssets" stroke="#2dd4bf" fill="#2dd4bf" fillOpacity={0.18} /><Area name="被动基准" type="monotone" dataKey="passiveBenchmark" stroke="#64748b" fill="#64748b" fillOpacity={0.05} strokeDasharray="5 5" /></AreaChart></ResponsiveContainer></div></Card></>}
    </div>
  );
}

function Metric({ label, value, danger }: { label: string; value: string; danger?: boolean }) {
  return <Card className="p-4"><p className="text-xs text-slate-500">{label}</p><p className={danger ? 'mt-2 font-mono text-xl text-[#f87171]' : 'mt-2 font-mono text-xl text-slate-100'}>{value}</p></Card>;
}
```

- [ ] **Step 3: Implement SettingsPage**

Replace `SettingsPage.tsx`:

```tsx
import { useI18n } from '../../i18n/I18nProvider';
import { Card } from '../../shared/ui/Card';
import { useAuthStore } from '../../stores/authStore';

export function SettingsPage() {
  const user = useAuthStore((state) => state.user);
  const { locale, setLocale } = useI18n();
  return (
    <div className="space-y-6">
      <div><p className="text-sm text-slate-500">账户设置</p><h1 className="text-3xl font-bold text-slate-100">设置</h1></div>
      <Card className="max-w-2xl p-5"><h2 className="font-semibold text-slate-100">账户</h2><p className="mt-3 text-sm text-slate-400">邮箱：{user?.email}</p></Card>
      <Card className="max-w-2xl p-5"><h2 className="font-semibold text-slate-100">语言</h2><select className="mt-3 rounded-xl border border-slate-700 bg-slate-900/80 px-3 py-2 text-sm" value={locale} onChange={(event) => setLocale(event.target.value as 'zh' | 'en')}><option value="zh">中文</option><option value="en">English</option></select></Card>
    </div>
  );
}
```

- [ ] **Step 4: Build pages**

Run:

```bash
cd web-frontend && npm run build
```

Expected: build succeeds.

- [ ] **Step 5: Commit remaining pages**

```bash
git add web-frontend/src/features/agents web-frontend/src/features/backtesting web-frontend/src/features/settings
git commit -m "feat: add agents backtesting and settings pages"
```

---

## Task 11: Final verification and source scan

**Files:**
- Modify only files required to fix verification failures.

- [ ] **Step 1: Run full test suite**

Run:

```bash
cd web-frontend && npm run test -- --run
```

Expected: all tests PASS.

- [ ] **Step 2: Run production build**

Run:

```bash
cd web-frontend && npm run build
```

Expected: TypeScript build and Vite build succeed; `web-frontend/dist/` exists.

- [ ] **Step 3: Scan source for forbidden user-facing terms**

Run:

```bash
cd web-frontend && grep -R "DeadBTC\|FloatBTC\|Step()\|TheoreticalUSD\|VolatilityRatio\|lunar" src || true
```

Expected: no output.

- [ ] **Step 4: Start dev server for manual UI verification**

Run:

```bash
cd web-frontend && npm run dev -- --host 127.0.0.1
```

Expected: Vite prints a local URL. Open the URL and verify these routes render: `/login`, `/register`, `/`, `/templates`, `/instances`, `/instances/new`, `/evolution`, `/agents`, `/backtesting`, `/settings`.

- [ ] **Step 5: Stop the dev server after manual verification**

Use Ctrl-C in the terminal running Vite.

- [ ] **Step 6: Commit verification fixes**

If Step 1, 2, or 3 required changes:

```bash
git add web-frontend
git commit -m "fix: resolve frontend verification issues"
```

If no files changed, do not create an empty commit.

---

## Self-Review Notes

Spec coverage:

- Complete `web-frontend/` Vite app: Tasks 1 and 6.
- Cosmic Dark Terminal theme: Tasks 2 and 5.
- Auth pages: Task 6.
- Dashboard: Task 7.
- Template and instance pages: Task 8.
- Optimization lab: Task 9.
- Agent and backtesting pages: Task 10.
- Shared services, mock fallback, feature flags, navigation, i18n: Tasks 3, 4, and 5.
- Verification: Task 11.

No unresolved placeholders are intentionally left in this plan. Domain names and user-facing strings are defined directly in the tasks. Later tasks use functions and types introduced in earlier tasks.
