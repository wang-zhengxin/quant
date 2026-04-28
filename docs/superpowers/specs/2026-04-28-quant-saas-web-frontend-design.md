# QuantSaaS Web Frontend Phase 12 Design

Date: 2026-04-28

## Scope

Build a complete `web-frontend/` React application for the QuantSaaS web UI described in `交易系统文档/Plan[含phase和提示词].md` Phase 12.

The first delivery will include the full page map, production-oriented structure, theme system, API service boundaries, and mock fallback data so the UI can run before the backend exists in this directory. The implementation will not include backend endpoints.

## Recommended approach

Use a complete frontend skeleton with API wrappers and centralized mock fallback.

This gives an immediately usable product-shaped UI while preserving the same service contracts needed for later backend integration. The alternative of strict real API calls would leave most pages unusable in the current empty project, while a purely static prototype would create avoidable integration rework.

## Technical architecture

Create an independent React 18 + TypeScript + Vite app under `web-frontend/`.

Primary dependencies:

- React 18 + TypeScript + Vite
- Tailwind CSS v4
- React Router v6
- TanStack Query
- Zustand
- Recharts
- motion/react
- lucide-react

Directory structure:

```text
web-frontend/
  src/
    app/                  # app entry, router, providers, shell
    features/
      auth/
      dashboard/
      strategies/
      evolution/
      agents/
      backtesting/
      settings/
    shared/
      config/             # navigation, features, strategy catalog
      mock/               # mock API data
      services/           # api client and domain services
      ui/                 # reusable UI primitives
      utils/              # formatting and helpers
    i18n/                 # lightweight i18n provider and dictionaries
```

## Visual system

Implement the Cosmic Dark Terminal visual language from the source document.

Core requirements:

- Deep navy-black background `#020617`.
- Three blurred ambient glows: coral `#ff8c6b`, sky blue `#0ea5e9`, teal `#2dd4bf`.
- Noise texture overlay with low opacity and color-dodge blending.
- Floating particle field and geometric decorations when motion is allowed.
- Static backdrop fallback for `prefers-reduced-motion`.
- Glassmorphism cards using transparent dark surfaces, white low-opacity borders, and backdrop blur.
- Active navigation in teal `#2dd4bf`; inactive navigation in slate tones.
- Inter for UI text and JetBrains Mono for numbers, money, ratios, timestamps, and scores.
- Thin custom scrollbar and responsive Bento grid.

## Layout

Unauthenticated routes use `AuthScaffold`, centered over the shared background.

Authenticated routes use `AppShell`:

- Fixed-height left Sidebar.
- Brand area with coral Activity icon.
- Navigation generated from `navItems` and filtered by `hasFeature()`.
- Footer settings navigation item.
- Topbar with API configuration status, Agent connection status, engine status, user email, and logout.
- Main content area with internal scrolling and max-width layout.

Responsive behavior:

- Desktop: sidebar width `w-64`, icon plus label.
- Smaller screens: sidebar width `w-16`, icon-only navigation.
- Bento grid: 1 column mobile, 2 columns tablet, 4 columns desktop.

## Pages

### Authentication

Routes:

- `/login`
- `/register`

Both use glass cards, form-level loading states, inline errors, and AuthProvider login flow. During development, mock authentication can issue a local demo token and user.

### Dashboard

Route: `/`

Features:

- Strategy instance selector with status badges and start/pause controls.
- `?instance=:id` selects an instance on load.
- Strategy overview card with total assets and user-facing asset distribution labels.
- Recharts area chart for equity snapshots with 7d / 30d / 90d range switches.
- Strategy journey card with user-friendly milestones.
- Query polling every 60 seconds for instance and equity data.

### Templates

Route: `/templates`

Uses local `strategyCatalog.ts` to show commercial strategy names, descriptions, supported markets, brand color accents, and create-instance actions.

### Instances

Routes:

- `/instances`
- `/instances/new`

The list page shows user instances with status, assets, creation time, dashboard/evolution links, and inline delete confirmation.

The create page is a two-step form:

1. Choose a strategy template.
2. Enter instance name, starting capital, monthly contribution, sealed asset amount, and risk preference.

Successful mock creation navigates to `/?instance=:id`.

### Evolution lab

Route: `/evolution`

Includes `optimize` and `library` tabs.

Optimize tab:

- Instance selector for evolvable instances.
- Task launch panel with population, generation count, spawn mode, and optional JSON input.
- Running task progress card with polling every 5 seconds.
- Historical task queue view.
- Current best parameter card.

Library tab:

- Historical parameter records sorted by time.
- User-facing role labels: candidate parameter, current best parameter, archived parameter.
- Candidate promotion confirmation.
- Link to backtesting for a selected parameter.

### Agents

Route: `/agents`

Shows execution-end connection status, last heartbeat, version, setup steps, local API key isolation guidance, and configuration status. It must never display API key values.

### Backtesting

Route: `/backtesting`

Includes instance selector, parameter-source form, start-backtest action, polling result state, summary metrics, strategy-vs-passive-DCA chart, and window score cards.

### Settings

Route: `/settings`

Provides account and language controls sufficient to close the navigation loop.

## Data and state

Use Zustand for client session state:

- `authStore`: token, user, loading, login, logout, localStorage persistence.

Use TanStack Query for server state:

- instances
- dashboard snapshots
- system status
- evolution tasks and genomes
- backtesting jobs

Use a single `apiClient`:

- Adds `Authorization: Bearer <token>` when present.
- Throws `ApiRequestError` for non-2xx responses.
- Logs out and redirects to `/login` on 401.
- Supports mock fallback through centralized service helpers.

Mock data must live under `src/shared/mock/`; components should not contain hardcoded backend-shaped demo data.

## Feature flags

`hasFeature(feature)` controls navigation and route availability.

Initial features:

- dashboard
- strategies
- agents
- risk
- backtesting
- settings

If a route is disabled, it redirects to `/` rather than showing a 404.

## User-facing language rules

All visible user strings go through i18n dictionaries.

The UI must avoid internal terms listed in the source document, including:

- `DeadBTC`
- `FloatBTC`
- `Step()`
- `TheoreticalUSD`
- `VolatilityRatio`
- `lunar`
- raw role strings such as `challenger` and `champion`

Use user-facing replacements such as:

- 长期持仓
- 活跃仓位
- 封存资产
- 总资产
- 可用资金
- 策略决策
- 候选参数
- 当前最优参数
- 参数优化
- 市场环境

## Error handling

- Disable fields and buttons during form submission.
- Display inline user-friendly errors.
- Use skeleton components for loading cards, charts, and tables.
- Use confirmation interactions for deletion, promotion, and task termination.
- Keep API failures local to the affected card/page when possible.

## Verification

Minimum verification before claiming completion:

1. Run `npm run build` inside `web-frontend/`.
2. Search generated source for forbidden user-visible internal terms.
3. If environment allows, start the dev server and manually inspect the main routes.

If browser verification is not possible, report that explicitly.

## Out of scope

- Implementing backend APIs.
- Implementing real authentication security.
- Adding trading, backtesting, or evolution computation logic.
- Serving `dist/` from a SaaS backend, because this directory currently contains no backend project.
