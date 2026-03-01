<script lang="ts">
  import { AreaChart, LineChart } from 'layerchart';
  import * as Chart from '$lib/components/ui/chart/index.js';
  import GlassCard from '$lib/components/primitives/GlassCard.svelte';
  import { Skeleton } from '$lib/components/ui/skeleton';
  import { deepAnalysis, deepLoading, refreshDeepAnalysis } from '$lib/state/app';
  import type { DeepTrendPoint, VolatilityPoint, OpponentShift } from '$lib/api/dtos';
  import { onMount } from 'svelte';

  type Tab = 'pressure' | 'tactical' | 'stability';
  let activeTab: Tab = 'pressure';
  let granularity: 'week' | 'month' = 'week';

  // Sort state for opponent table
  let sortKey: keyof OpponentShift = 'matches';
  let sortDir: 'asc' | 'desc' = 'desc';

  $: drift = $deepAnalysis?.matchVsClassBehavioralDrift;
  $: hasClassData = (drift?.class?.sessions ?? 0) > 0;
  $: hasMatchData = (drift?.match?.sessions ?? 0) > 0;
  $: canCompare = hasClassData && hasMatchData;

  $: sortedOpponents = $deepAnalysis
    ? [...$deepAnalysis.opponentBehavioralShift].sort((a, b) => {
        const av = a[sortKey] as number;
        const bv = b[sortKey] as number;
        return sortDir === 'desc' ? bv - av : av - bv;
      })
    : [];

  function setSort(key: keyof OpponentShift) {
    if (sortKey === key) sortDir = sortDir === 'desc' ? 'asc' : 'desc';
    else { sortKey = key; sortDir = 'desc'; }
  }

  $: refreshDeepAnalysis(granularity);

  onMount(() => refreshDeepAnalysis(granularity));

  // ── Formatting ─────────────────────────────────────────────
  function pct(v: number) { return `${Math.round(v * 100)}%`; }
  function fix2(v: number) { return v.toFixed(2); }
  function delta(v: number, invert = false) {
    const bad = invert ? v > 0 : v < 0;
    const sign = v >= 0 ? '+' : '';
    return { label: `${sign}${v.toFixed(2)}`, bad };
  }
  function slopeLabel(v: number) {
    if (Math.abs(v) < 0.01) return '—';
    return v > 0 ? `↑ ${v.toFixed(2)}` : `↓ ${Math.abs(v).toFixed(2)}`;
  }
  function slopeClass(v: number, positiveIsGood: boolean) {
    if (Math.abs(v) < 0.01) return 'neutral';
    return (v > 0) === positiveIsGood ? 'good' : 'bad';
  }

  function latestValue(pts: DeepTrendPoint[]) {
    return pts.length ? pts[pts.length - 1].value.toFixed(2) : '--';
  }

  function periodDelta(pts: DeepTrendPoint[]) {
    if (pts.length < 2) return null;
    const prev = pts[pts.length - 2].value;
    const curr = pts[pts.length - 1].value;
    const d = curr - prev;
    return { value: d, pct: prev !== 0 ? (d / Math.abs(prev)) * 100 : 0 };
  }

  // Chart configs
  const trendConfig = {
    value: { label: 'Value', color: 'var(--brand)' }
  } satisfies Chart.ChartConfig;

  const setDiffConfig = {
    value: { label: 'Set Differential', color: 'var(--brand)' }
  } satisfies Chart.ChartConfig;

  const volConfig = {
    composureStdDev: { label: 'Composure σ', color: 'var(--brand)' },
    rushingStdDev: { label: 'Rushing σ', color: 'oklch(0.696 0.17 162.48)' }
  } satisfies Chart.ChartConfig;

  const trendSeries = [{ key: 'value', label: 'Value', color: 'var(--brand)' }];
  const setDiffSeries = [{ key: 'value', label: 'Set Differential', color: 'var(--brand)' }];
  const volSeries = [
    { key: 'composureStdDev', label: 'Composure σ', color: 'var(--brand)' },
    { key: 'rushingStdDev', label: 'Rushing σ', color: 'oklch(0.696 0.17 162.48)' }
  ];
</script>

<div class="page">
  <!-- ── Header ──────────────────────────────────────────── -->
  <div class="page-header">
    <h1 class="page-title">Deep Analytics</h1>
    <div class="controls">
      <select bind:value={granularity} class="gran-select">
        <option value="week">Weekly</option>
        <option value="month">Monthly</option>
      </select>
    </div>
  </div>

  <!-- ── Tab bar ─────────────────────────────────────────── -->
  <div class="tabs">
    <button class="tab" class:active={activeTab === 'pressure'} onclick={() => (activeTab = 'pressure')}>
      Pressure &amp; Discipline
    </button>
    <button class="tab" class:active={activeTab === 'tactical'} onclick={() => (activeTab = 'tactical')}>
      Tactical Growth
    </button>
    <button class="tab" class:active={activeTab === 'stability'} onclick={() => (activeTab = 'stability')}>
      Opponent &amp; Stability
    </button>
  </div>

  {#if $deepLoading && !$deepAnalysis}
    <div class="sections">
      <section>
        <h2 class="section-title mb-3">Match vs Class Drift</h2>
        <div class="grid-2">
          {#each Array(2) as _}
            <GlassCard className="p-5 space-y-3">
              <Skeleton class="h-4 w-36" />
              <Skeleton class="h-8 w-28" />
              <Skeleton class="h-8 w-32" />
            </GlassCard>
          {/each}
        </div>
      </section>

      <section>
        <h2 class="section-title mb-3">Composure Threshold Analysis</h2>
        <div class="grid-3">
          {#each Array(3) as _}
            <GlassCard className="p-5 space-y-3">
              <Skeleton class="h-4 w-24" />
              <Skeleton class="h-6 w-full" />
              <Skeleton class="h-6 w-full" />
              <Skeleton class="h-6 w-full" />
            </GlassCard>
          {/each}
        </div>
      </section>

      <section>
        <h2 class="section-title mb-3">Focus Adherence Impact</h2>
        <div class="grid-3">
          {#each Array(3) as _}
            <GlassCard className="p-5 space-y-3">
              <Skeleton class="h-4 w-20" />
              <Skeleton class="h-6 w-full" />
              <Skeleton class="h-6 w-full" />
              <Skeleton class="h-6 w-full" />
            </GlassCard>
          {/each}
        </div>
      </section>
    </div>
  {:else if !$deepAnalysis}
    <p class="caption mt-8 text-text-secondary">No data available.</p>
  {:else}
    {@const d = $deepAnalysis}

    <!-- ══ TAB 1: PRESSURE & DISCIPLINE ══════════════════════ -->
    {#if activeTab === 'pressure'}
      <div class="sections">

        <!-- Match vs Class Behavioral Drift -->
        <section>
          <h2 class="section-title mb-3">Match vs Class Drift</h2>
          <p class="caption mb-4 text-text-secondary">How your performance metrics change under competitive pressure vs training.</p>
          <div class="grid-2">
            <GlassCard className="p-5">
              <p class="card-label mb-1">Class Sessions</p>
              {#if hasClassData && drift}
                <div class="drift-stats">
                  <div><span class="card-label">Rushing</span><span class="card-value-sm">{fix2(drift.class.avgRushingIndex)}</span></div>
                  <div><span class="card-label">Composure</span><span class="card-value-sm">{fix2(drift.class.avgComposure)}</span></div>
                </div>
              {:else}
                <p class="caption mt-3 text-text-secondary">No class sessions recorded.</p>
              {/if}
            </GlassCard>
            <GlassCard className="p-5">
              <p class="card-label mb-1">Competitive Sessions</p>
              {#if hasMatchData && drift}
                {@const dr = delta(drift.deltaRushingIndex, true)}
                {@const dc = delta(drift.deltaComposure)}
                <div class="drift-stats">
                  <div>
                    <span class="card-label">Rushing</span>
                    <span class="card-value-sm">{fix2(drift.match.avgRushingIndex)}</span>
                    {#if canCompare}<span class="delta-chip" class:bad={dr.bad} class:good={!dr.bad}>{dr.label}</span>{/if}
                  </div>
                  <div>
                    <span class="card-label">Composure</span>
                    <span class="card-value-sm">{fix2(drift.match.avgComposure)}</span>
                    {#if canCompare}<span class="delta-chip" class:bad={dc.bad} class:good={!dc.bad}>{dc.label}</span>{/if}
                  </div>
                </div>
              {:else}
                <p class="caption mt-3 text-text-secondary">No competitive sessions recorded.</p>
              {/if}
            </GlassCard>
          </div>
          {#if !canCompare}
            <p class="caption mt-3 text-text-secondary">Deltas will appear once you have both class and competitive sessions.</p>
          {/if}
        </section>

        <!-- Composure Threshold Analysis -->
        <section>
          <h2 class="section-title mb-3">Composure Threshold Analysis</h2>
          <p class="caption mb-4 text-text-secondary">Win rate and rushing index bucketed by your composure level during the session.</p>
          <div class="grid-3">
            {#each [
              { label: 'Low  (<5)', key: 'low', color: 'red' },
              { label: 'Mid  (5–7)', key: 'mid', color: 'amber' },
              { label: 'High (>7)', key: 'high', color: 'green' }
            ] as bucket}
              {@const b = d.composureThresholdAnalysis[bucket.key as 'low' | 'mid' | 'high']}
              <GlassCard className="p-5">
                <p class="card-label mb-3 threshold-{bucket.color}">{bucket.label}</p>
                <div class="stat-rows">
                  <div class="stat-row"><span class="card-label">Sessions</span><span class="body-strong text-text-primary">{b.sessions}</span></div>
                  <div class="stat-row"><span class="card-label">Win Rate</span><span class="body-strong text-text-primary">{pct(b.winRate)}</span></div>
                  <div class="stat-row"><span class="card-label">Avg Rushing</span><span class="body-strong text-text-primary">{fix2(b.avgRushingIndex)}</span></div>
                  <div class="stat-row"><span class="card-label">Avg Composure</span><span class="body-strong text-text-primary">{fix2(b.avgComposure)}</span></div>
                </div>
              </GlassCard>
            {/each}
          </div>
        </section>

        <!-- Focus Adherence Impact -->
        <section>
          <h2 class="section-title mb-3">Focus Adherence Impact</h2>
          <p class="caption mb-4 text-text-secondary">How closely following your pre-match focus affects rushing and win rate.</p>
          <div class="grid-3">
            {#each [
              { label: 'Followed', key: 'yes' },
              { label: 'Partial', key: 'partial' },
              { label: 'Ignored', key: 'no' }
            ] as seg}
              {@const b = d.focusAdherenceImpact[seg.key as 'yes' | 'partial' | 'no']}
              <GlassCard className="p-5">
                <p class="card-label mb-3">{seg.label}</p>
                <div class="stat-rows">
                  <div class="stat-row"><span class="card-label">Sessions</span><span class="body-strong text-text-primary">{b.sessions}</span></div>
                  <div class="stat-row"><span class="card-label">Win Rate</span><span class="body-strong text-text-primary">{pct(b.winRate)}</span></div>
                  <div class="stat-row"><span class="card-label">Avg Rushing</span><span class="body-strong text-text-primary">{fix2(b.avgRushingIndex)}</span></div>
                </div>
              </GlassCard>
            {/each}
          </div>
        </section>

      </div>

    <!-- ══ TAB 2: TACTICAL GROWTH ═════════════════════════════ -->
    {:else if activeTab === 'tactical'}
      <div class="sections">

        <!-- Rally Density Trend -->
        <section>
          <h2 class="section-title mb-3">Rally Density Trend</h2>
          <p class="caption mb-4 text-text-secondary">Long rallies per minute — higher means more sustained point play.</p>
          {#if d.rallyDensityTrend.length === 0}
            <GlassCard className="p-5"><p class="caption text-text-secondary">Insufficient data.</p></GlassCard>
          {:else}
            <GlassCard className="p-5">
              <div class="chart-header">
                <p class="card-label">Rally density</p>
                <p class="body-strong text-text-primary">{latestValue(d.rallyDensityTrend)}</p>
              </div>
              <Chart.Container config={trendConfig} class="h-[100px] w-full">
                <AreaChart
                  data={d.rallyDensityTrend}
                  x="bucketStartDate"
                  y="value"
                  series={trendSeries}
                  axis={false}
                  grid={false}
                  rule={false}
                  points={true}
                />
              </Chart.Container>
            </GlassCard>
          {/if}
        </section>

        <!-- Direction Changes Trend -->
        <section>
          <h2 class="section-title mb-3">Direction Changes Trend</h2>
          <p class="caption mb-4 text-text-secondary">Direction changes per minute — indicates tactical variety and movement intensity.</p>
          {#if d.directionChangesTrend.length === 0}
            <GlassCard className="p-5"><p class="caption text-text-secondary">Insufficient data.</p></GlassCard>
          {:else}
            {@const pd = periodDelta(d.directionChangesTrend)}
            <GlassCard className="p-5">
              <div class="chart-header">
                <p class="card-label">Dir. changes / min</p>
                <div class="flex items-center gap-2">
                  <p class="body-strong text-text-primary">{latestValue(d.directionChangesTrend)}</p>
                  {#if pd}
                    <span class="delta-chip" class:good={pd.value >= 0} class:bad={pd.value < 0}>
                      {pd.value >= 0 ? '+' : ''}{pd.value.toFixed(2)}
                    </span>
                  {/if}
                </div>
              </div>
              <Chart.Container config={trendConfig} class="h-[100px] w-full">
                <AreaChart
                  data={d.directionChangesTrend}
                  x="bucketStartDate"
                  y="value"
                  series={trendSeries}
                  axis={false}
                  grid={false}
                  rule={false}
                  points={true}
                />
              </Chart.Container>
            </GlassCard>
          {/if}
        </section>

        <!-- Set Differential Trend -->
        <section>
          <h2 class="section-title mb-3">Set Differential Trend</h2>
          <p class="caption mb-4 text-text-secondary">Average set differential per period. Above zero means more sets won than lost.</p>
          {#if d.setDifferentialTrend.length === 0}
            <GlassCard className="p-5"><p class="caption text-text-secondary">Insufficient data.</p></GlassCard>
          {:else}
            <GlassCard className="p-5">
              <div class="chart-header">
                <p class="card-label">Avg set differential</p>
                <p class="body-strong text-text-primary">{latestValue(d.setDifferentialTrend)}</p>
              </div>
              <Chart.Container config={setDiffConfig} class="h-[100px] w-full">
                <LineChart
                  data={d.setDifferentialTrend}
                  x="bucketStartDate"
                  y="value"
                  series={setDiffSeries}
                  axis={false}
                  grid={false}
                  rule={false}
                  points={true}
                  annotations={[{ type: 'line', y: 0 }]}
                />
              </Chart.Container>
              <div class="flex justify-between mt-1">
                <span class="caption text-[#3d7a20]">▲ won</span>
                <span class="caption text-text-secondary">baseline 0</span>
                <span class="caption text-[#a02828]">▼ lost</span>
              </div>
            </GlassCard>
          {/if}
        </section>

      </div>

    <!-- ══ TAB 3: OPPONENT & STABILITY ════════════════════════ -->
    {:else if activeTab === 'stability'}
      <div class="sections">

        <!-- Opponent Behavioral Shift -->
        <section>
          <h2 class="section-title mb-3">Opponent Behavioral Shift</h2>
          <p class="caption mb-4 text-text-secondary">How your metrics trend across matches against each opponent. Click column headers to sort.</p>
          {#if sortedOpponents.length === 0}
            <GlassCard className="p-5"><p class="caption text-text-secondary">No opponent data.</p></GlassCard>
          {:else}
            <GlassCard className="p-0">
              <div class="opp-table-wrap">
                <table class="opp-table">
                  <thead>
                    <tr>
                      <th class="opp-th name-col">Opponent</th>
                      {#each [
                        { key: 'matches', label: 'Matches' },
                        { key: 'avgRushingIndex', label: 'Rush' },
                        { key: 'avgComposure', label: 'Comp.' },
                        { key: 'avgSetDifferential', label: 'Set Diff' },
                        { key: 'rushingSlope', label: 'Rush Trend' },
                        { key: 'composureSlope', label: 'Comp. Trend' }
                      ] as col}
                        <th class="opp-th" onclick={() => setSort(col.key as keyof OpponentShift)}>
                          {col.label}
                          {#if sortKey === col.key}<span class="sort-arrow">{sortDir === 'desc' ? '↓' : '↑'}</span>{/if}
                        </th>
                      {/each}
                    </tr>
                  </thead>
                  <tbody>
                    {#each sortedOpponents as opp}
                      <tr class="opp-row">
                        <td class="opp-td name-col body-strong text-text-primary">{opp.opponentName}</td>
                        <td class="opp-td">{opp.matches}</td>
                        <td class="opp-td">{fix2(opp.avgRushingIndex)}</td>
                        <td class="opp-td">{fix2(opp.avgComposure)}</td>
                        <td class="opp-td">
                          <span class:positive={opp.avgSetDifferential > 0} class:negative={opp.avgSetDifferential < 0}>
                            {opp.avgSetDifferential > 0 ? '+' : ''}{fix2(opp.avgSetDifferential)}
                          </span>
                        </td>
                        <td class="opp-td slope {slopeClass(opp.rushingSlope, false)}">{slopeLabel(opp.rushingSlope)}</td>
                        <td class="opp-td slope {slopeClass(opp.composureSlope, true)}">{slopeLabel(opp.composureSlope)}</td>
                      </tr>
                    {/each}
                  </tbody>
                </table>
              </div>
            </GlassCard>
          {/if}
        </section>

        <!-- Weekly Volatility -->
        <section>
          <h2 class="section-title mb-3">Weekly Volatility</h2>
          <p class="caption mb-4 text-text-secondary">Standard deviation of composure and rushing per period. Falling lines indicate stabilization.</p>
          {#if d.weeklyVolatility.length === 0}
            <GlassCard className="p-5"><p class="caption text-text-secondary">Insufficient data.</p></GlassCard>
          {:else}
            <GlassCard className="p-5">
              <Chart.Container config={volConfig} class="h-[120px] w-full">
                <LineChart
                  data={d.weeklyVolatility}
                  x="weekStartDate"
                  series={volSeries}
                  axis={false}
                  grid={false}
                  rule={false}
                  points={true}
                />
              </Chart.Container>
              <div class="vol-legend mt-2">
                <span class="legend-dot brand"></span>
                <span class="caption text-text-secondary">Composure σ</span>
                <span class="legend-dot teal"></span>
                <span class="caption text-text-secondary">Rushing σ</span>
              </div>
            </GlassCard>
          {/if}
        </section>

        <!-- Clutch + Fatigue row -->
        <div class="grid-2">

          <!-- Clutch Indicator -->
          <section>
            <h2 class="section-title mb-3">Clutch Indicator</h2>
            <p class="caption mb-4 text-text-secondary">Performance in close matches where |set differential| ≤ 2.</p>
            <GlassCard className="p-5">
              <div class="stat-rows">
                <div class="stat-row"><span class="card-label">Clutch Matches</span><span class="body-strong text-text-primary">{d.clutchIndicator.clutchMatches}</span></div>
                <div class="stat-row"><span class="card-label">With Result</span><span class="body-strong text-text-primary">{d.clutchIndicator.clutchMatchesWithResult}</span></div>
                <div class="stat-row"><span class="card-label">Win Rate</span><span class="body-strong text-[#3d7a20]">{pct(d.clutchIndicator.winRate)}</span></div>
              </div>
            </GlassCard>
          </section>

          <!-- Fatigue Signal -->
          <section>
            <h2 class="section-title mb-3">Fatigue Signal</h2>
            <p class="caption mb-4 text-text-secondary">How back-to-back or weekend scheduling affects your next-day metrics.</p>
            <GlassCard className="p-5">
              <div class="stat-rows">
                <div class="stat-row"><span class="card-label">Adjacent Day Pairs</span><span class="body-strong text-text-primary">{d.fatigueSignal.adjacentDayPairs}</span></div>
                {#if d.fatigueSignal.adjacentDayPairs > 0}
                  {@const rd = delta(d.fatigueSignal.avgNextDayRushingDelta, true)}
                  {@const cd = delta(d.fatigueSignal.avgNextDayComposureDelta)}
                  <div class="stat-row">
                    <span class="card-label">Next-day Rushing Δ</span>
                    <span class="body-strong" class:text-rose-600={rd.bad} class:text-text-primary={!rd.bad}>{rd.label}</span>
                  </div>
                  <div class="stat-row">
                    <span class="card-label">Next-day Composure Δ</span>
                    <span class="body-strong" class:text-rose-600={cd.bad} class:text-text-primary={!cd.bad}>{cd.label}</span>
                  </div>
                {/if}
                <div class="stat-row"><span class="card-label">Weekend Pairs</span><span class="body-strong text-text-primary">{d.fatigueSignal.weekendPairs}</span></div>
                <div class="stat-row">
                  <span class="card-label">Sat→Sun Rushing Δ</span>
                  <span class="body-strong text-text-primary">
                    {d.fatigueSignal.saturdayToSundayRushing != null ? fix2(d.fatigueSignal.saturdayToSundayRushing) : 'N/A'}
                  </span>
                </div>
              </div>
            </GlassCard>
          </section>

        </div>
      </div>
    {/if}
  {/if}
</div>

<style>
  .page { padding: 28px; display: flex; flex-direction: column; gap: 20px; }

  .page-header { display: flex; align-items: center; justify-content: space-between; gap: 16px; }

  .controls { display: flex; gap: 10px; align-items: center; }

  .gran-select {
    height: 34px; padding: 0 10px;
    border-radius: 9px;
    border: 1px solid var(--color-border);
    background: var(--color-background);
    color: var(--text-primary);
    font-size: 13px; font-weight: 500;
    font-family: var(--font-base);
    outline: none;
  }

  .tabs {
    display: flex; gap: 4px;
    background: rgba(64,68,78,0.06);
    border-radius: 10px; padding: 4px;
    width: fit-content;
  }

  .tab {
    appearance: none; border: none; background: transparent;
    padding: 7px 16px; border-radius: 7px;
    font-size: 13px; font-weight: 500;
    color: var(--text-secondary); cursor: pointer;
    transition: background 100ms, color 100ms;
  }

  .tab:hover:not(.active) { background: rgba(64,68,78,0.07); color: var(--text-primary); }

  .tab.active { background: white; color: var(--text-primary); font-weight: 600; box-shadow: 0 1px 4px rgba(0,0,0,0.08); }

  .sections { display: flex; flex-direction: column; gap: 28px; }

  .grid-2 { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }
  .grid-3 { display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 16px; }

  .drift-stats { display: flex; flex-direction: column; gap: 12px; margin-top: 12px; }
  .drift-stats > div { display: flex; align-items: center; gap: 10px; }

  .card-value-sm { font-size: 22px; font-weight: 640; color: var(--text-primary); }

  .delta-chip {
    font-size: 11px; font-weight: 700; padding: 2px 7px;
    border-radius: 6px; line-height: 1.5;
  }
  .delta-chip.good { background: rgba(115,186,74,0.14); color: #3d7a20; }
  .delta-chip.bad  { background: rgba(200,60,60,0.1);  color: #a02828; }

  .threshold-red   { color: #a02828; }
  .threshold-amber { color: #c8932a; }
  .threshold-green { color: #3d7a20; }

  .stat-rows { display: flex; flex-direction: column; gap: 10px; }
  .stat-row  { display: flex; align-items: center; justify-content: space-between; }

  .chart-header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 10px; }

  /* Opponent table */
  .opp-table-wrap { overflow-x: auto; border-radius: var(--radius-card); }
  .opp-table { width: 100%; border-collapse: collapse; font-size: 13px; }
  .opp-th {
    padding: 10px 14px; text-align: right;
    font-size: 11px; font-weight: 600; letter-spacing: 0.04em;
    text-transform: uppercase; color: var(--text-secondary);
    background: rgba(64,68,78,0.04);
    border-bottom: 1px solid rgba(36,36,36,0.08);
    cursor: pointer; white-space: nowrap; user-select: none;
  }
  .opp-th:hover { color: var(--text-primary); }
  .opp-th.name-col { text-align: left; }
  .sort-arrow { margin-left: 4px; opacity: 0.7; }
  .opp-row:hover { background: rgba(64,68,78,0.04); }
  .opp-td { padding: 11px 14px; text-align: right; border-bottom: 1px solid rgba(36,36,36,0.06); }
  .opp-td.name-col { text-align: left; }
  .positive { color: #3d7a20; }
  .negative { color: #a02828; }
  .slope.good { color: #3d7a20; font-weight: 600; }
  .slope.bad  { color: #a02828; font-weight: 600; }
  .slope.neutral { color: var(--text-secondary); }

  .vol-legend { display: flex; align-items: center; gap: 8px; }
  .legend-dot { width: 10px; height: 10px; border-radius: 50%; display: inline-block; flex-shrink: 0; }
  .legend-dot.brand { background: var(--brand); }
  .legend-dot.teal { background: oklch(0.696 0.17 162.48); }
</style>
