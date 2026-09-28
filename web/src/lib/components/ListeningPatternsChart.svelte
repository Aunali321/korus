<script lang="ts">
    import type { ListeningPatterns } from "$lib/types";

    let { patterns }: { patterns: ListeningPatterns } = $props();

    interface View {
        label: string;
        unit: string;
        source: keyof ListeningPatterns;
        keys: string[];
        name: (i: number) => string;
        tick: (i: number) => boolean;
    }

    const DAYS = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];
    const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];

    // The server sends only buckets that have plays, keyed by zero-padded
    // hour and month and by Go's Sunday-first weekday number.
    const views = {
        hour: {
            label: "Hour",
            unit: "hour",
            source: "by_hour",
            keys: Array.from({ length: 24 }, (_, h) => String(h).padStart(2, "0")),
            name: (h) => `${h % 12 || 12}${h < 12 ? "am" : "pm"}`,
            tick: (h) => h % 6 === 0,
        },
        day: {
            label: "Day",
            unit: "day",
            source: "by_day",
            keys: DAYS.map((_, d) => String(d)),
            name: (d) => DAYS[d],
            tick: () => true,
        },
        month: {
            label: "Month",
            unit: "month",
            source: "by_month",
            keys: MONTHS.map((_, m) => String(m + 1).padStart(2, "0")),
            name: (m) => MONTHS[m],
            tick: () => true,
        },
    } satisfies Record<string, View>;

    let active = $state<keyof typeof views>("hour");

    const view: View = $derived(views[active]);
    const bars = $derived.by(() => {
        const counts = new Map(patterns[view.source].map((b) => [b.label, b.value]));
        return view.keys.map((key, i) => ({ name: view.name(i), value: counts.get(key) ?? 0 }));
    });
    const max = $derived(Math.max(1, ...bars.map((b) => b.value)));
    const peak = $derived(bars.reduce((best, b) => (b.value > best.value ? b : best)));
</script>

<div class="bg-zinc-900 border border-zinc-800 rounded-xl p-4 md:p-6">
    <div class="flex flex-wrap items-center justify-between gap-3 mb-6">
        <p class="text-sm text-zinc-400">
            Most active {view.unit}:
            <span class="text-zinc-100 font-medium">{peak.name}</span>
        </p>
        <div class="flex gap-1 bg-zinc-950 rounded-lg p-1" role="group" aria-label="Group plays by">
            {#each Object.entries(views) as [key, v] (key)}
                <button
                    onclick={() => (active = key as keyof typeof views)}
                    aria-pressed={active === key}
                    class="px-3 py-1 rounded-md text-xs {active === key
                        ? 'bg-zinc-800 text-white'
                        : 'text-zinc-400 hover:text-white'}"
                >
                    {v.label}
                </button>
            {/each}
        </div>
    </div>

    <ol class="flex items-end gap-0.5 h-32 border-b border-zinc-800" aria-label="Plays by {view.unit}">
        {#each bars as bar, i (bar.name)}
            <li class="group flex-1 h-full flex items-end">
                <div
                    class="bar relative w-full rounded-t bg-emerald-500/70 group-hover:bg-emerald-400 {bar.value > 0 ? 'min-h-0.5' : ''}"
                    style:height="{(bar.value / max) * 100}%"
                >
                    <span
                        aria-hidden="true"
                        class="tooltip absolute bottom-full mb-2 px-2 py-1 rounded-md bg-zinc-800 border border-zinc-700 text-xs text-zinc-100 whitespace-nowrap pointer-events-none {i < 2
                            ? 'left-0'
                            : i >= bars.length - 2
                              ? 'right-0'
                              : 'left-1/2 -translate-x-1/2'}"
                    >
                        {bar.name}: {bar.value} {bar.value === 1 ? "play" : "plays"}
                    </span>
                </div>
                <span class="sr-only">{bar.name}: {bar.value} {bar.value === 1 ? "play" : "plays"}</span>
            </li>
        {/each}
    </ol>
    <div class="flex gap-0.5 mt-2" aria-hidden="true">
        {#each bars as bar, i (bar.name)}
            <span class="flex-1 text-center text-[10px] text-zinc-500 whitespace-nowrap">
                {view.tick(i) ? bar.name : ""}
            </span>
        {/each}
    </div>
</div>

<style>
    .bar {
        transition:
            height var(--dur-slow) var(--ease-out-expo),
            background-color var(--dur-base) var(--ease-soft);
    }
    .tooltip {
        opacity: 0;
        transition: opacity var(--dur-fast) var(--ease-soft);
    }
    li:hover .tooltip {
        opacity: 1;
    }
</style>
