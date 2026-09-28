<script lang="ts">
    import MicVocal from "@lucide/svelte/icons/mic-vocal";
    import Disc3 from "@lucide/svelte/icons/disc-3";
    import { goto } from "$app/navigation";
    import BarChart3 from "@lucide/svelte/icons/bar-chart-3";
    import Clock from "@lucide/svelte/icons/clock";
    import Flame from "@lucide/svelte/icons/flame";
    import { api } from "$lib/api";
    import { player } from "$lib/stores/player.svelte";
    import { settings } from "$lib/stores/settings.svelte";
    import { getArtistNames, type Song, countLabel, timeAgo } from "$lib/types";
    import Card from "$lib/components/Card.svelte";
    import Artwork from "$lib/components/Artwork.svelte";
    import StatTile from "$lib/components/StatTile.svelte";
    import ExpandableSection from "$lib/components/ExpandableSection.svelte";
    import ListeningPatternsChart from "$lib/components/ListeningPatternsChart.svelte";
    import type { PageData } from "./$types";

    let { data }: { data: PageData } = $props();

    let activeTab = $state<"overview" | "history" | "streaks">("overview");

    const periods = [
        { value: "hour", label: "Hour" },
        { value: "today", label: "Today" },
        { value: "week", label: "Week" },
        { value: "month", label: "Month" },
        { value: "year", label: "Year" },
        { value: "all_time", label: "All Time" },
    ];

    const period = $derived(data.period);
    const stats = $derived(data.bundle.stats);
    const history = $derived(data.bundle.history);
    const insights = $derived(data.bundle.insights);
    const topSongs = $derived(stats.top_songs.map((item) => item.song));

    function selectPeriod(value: string) {
        goto(`?period=${value}`, { replaceState: true, noScroll: true, keepFocus: true });
    }

    // History repeats songs, so a tap plays the one song the way a track row
    // without a list does rather than queueing the history itself.
    function playFromHistory(song: Song) {
        if (settings.radioEnabled) player.startRadio(song);
        else player.play(song);
    }

    function formatDuration(seconds: number): string {
        if (!seconds) return "0m";
        const hours = Math.floor(seconds / 3600);
        const mins = Math.floor((seconds % 3600) / 60);
        if (hours > 0) return `${hours}h ${mins}m`;
        return `${mins}m`;
    }
</script>

{#snippet rank(i: number)}
    <div class="absolute top-2 left-2 w-6 h-6 bg-black/70 rounded-full flex items-center justify-center text-xs font-bold z-10 pointer-events-none">
        {i + 1}
    </div>
{/snippet}

<div class="p-4 md:p-6 space-y-6">
    <div class="space-y-4">
        <div class="flex flex-col md:flex-row md:items-center md:justify-between gap-4">
            <div class="flex flex-col md:flex-row md:items-center gap-4 md:gap-6">
                <h2 class="text-2xl md:text-3xl font-bold">Stats</h2>
                <div class="flex gap-1 bg-zinc-900 rounded-lg p-1 overflow-x-auto">
                    <button
                        onclick={() => (activeTab = "overview")}
                        class="flex items-center gap-2 px-3 md:px-4 py-2 rounded-md text-sm whitespace-nowrap {activeTab === 'overview'
                            ? 'bg-zinc-800 text-white'
                            : 'text-zinc-400 hover:text-white'}"
                    >
                        <BarChart3 size={16} />
                        Overview
                    </button>
                    <button
                        onclick={() => (activeTab = "history")}
                        class="flex items-center gap-2 px-3 md:px-4 py-2 rounded-md text-sm whitespace-nowrap {activeTab === 'history'
                            ? 'bg-zinc-800 text-white'
                            : 'text-zinc-400 hover:text-white'}"
                    >
                        <Clock size={16} />
                        History
                    </button>
                    <button
                        onclick={() => (activeTab = "streaks")}
                        class="flex items-center gap-2 px-3 md:px-4 py-2 rounded-md text-sm whitespace-nowrap {activeTab === 'streaks'
                            ? 'bg-zinc-800 text-white'
                            : 'text-zinc-400 hover:text-white'}"
                    >
                        <Flame size={16} />
                        Streaks
                    </button>
                </div>
            </div>

            {#if activeTab === "overview"}
                <div class="flex flex-wrap gap-2">
                    {#each periods as p}
                        <button
                            onclick={() => selectPeriod(p.value)}
                            class="px-3 py-1.5 rounded-full text-sm {period === p.value
                                ? 'bg-emerald-500 text-black'
                                : 'text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800'}"
                        >
                            {p.label}
                        </button>
                    {/each}
                </div>
            {/if}
        </div>
    </div>

    {#if activeTab === "overview"}
        <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
            <StatTile value={stats.total_plays} label="Total Plays" accent="text-emerald-400" />
            <StatTile value={formatDuration(stats.total_duration)} label="Listening Time" accent="text-cyan-400" />
            <StatTile value={stats.unique_songs} label="Unique Songs" accent="text-purple-400" />
            <StatTile value={stats.unique_artists} label="Unique Artists" accent="text-pink-400" />
        </div>

        {#if stats.total_plays > 0}
            {#if stats.top_songs.length > 0}
                <ExpandableSection title="Top Songs" items={stats.top_songs} limit={5}>
                    {#snippet children(items)}
                        <div class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-5 gap-4">
                            {#each items as item, i (item.song.id)}
                                <div class="relative">
                                    {@render rank(i)}
                                    <Card
                                        title={item.song.title}
                                        subtitle={countLabel(item.play_count, 'play')}
                                        image={api.getArtworkUrl(item.song.id)}
                                        onPlay={() => player.playQueue(topSongs, i)}
                                    />
                                </div>
                            {/each}
                        </div>
                    {/snippet}
                </ExpandableSection>
            {/if}

            {#if stats.top_artists.length > 0}
                <ExpandableSection title="Top Artists" items={stats.top_artists} limit={6}>
                    {#snippet children(items)}
                        <div class="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-6 gap-4">
                            {#each items as item, i (item.artist.id)}
                                <div class="relative">
                                    {@render rank(i)}
                                    <Card
                                        title={item.artist.name}
                                        subtitle={countLabel(item.play_count, 'play')}
                                        image={item.artist.image_path ? api.getArtistImageUrl(item.artist.id) : undefined}
                                        icon={MicVocal}
                                        href="/artists/{item.artist.id}"
                                        rounded
                                    />
                                </div>
                            {/each}
                        </div>
                    {/snippet}
                </ExpandableSection>
            {/if}

            {#if stats.top_albums.length > 0}
                <ExpandableSection title="Top Albums" items={stats.top_albums} limit={5}>
                    {#snippet children(items)}
                        <div class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-5 gap-4">
                            {#each items as item, i (item.album.id)}
                                <div class="relative">
                                    {@render rank(i)}
                                    <Card
                                        title={item.album.title}
                                        subtitle={countLabel(item.play_count, 'play')}
                                        image={api.getArtworkUrl(item.album.id, "album")}
                                        icon={Disc3}
                                        href="/albums/{item.album.id}"
                                    />
                                </div>
                            {/each}
                        </div>
                    {/snippet}
                </ExpandableSection>
            {/if}

            <section>
                <h3 class="text-xl font-bold mb-4">Listening Patterns</h3>
                <ListeningPatternsChart patterns={stats.listening_patterns} />
            </section>

            <section>
                <h3 class="text-xl font-bold mb-4">Discovery</h3>
                <div class="grid grid-cols-3 gap-4">
                    <StatTile value={stats.discovery.new_artists} label="New Artists" accent="text-emerald-400" />
                    <StatTile value={stats.discovery.new_songs} label="New Songs" accent="text-cyan-400" />
                    <StatTile
                        value="{Math.round(stats.discovery.exploration_rate * 100)}%"
                        label="Exploration"
                        accent="text-purple-400"
                    />
                </div>
            </section>
        {:else}
            <div class="text-center py-12 text-zinc-500">
                <p>No listening data yet</p>
                <p class="text-sm mt-1">
                    Start playing music to see your stats!
                </p>
            </div>
        {/if}
    {:else if activeTab === "history"}
        {#if history.length > 0}
            <ul class="space-y-2">
                {#each history as item (item.id)}
                    <li>
                        <button
                            onclick={() => playFromHistory(item.song)}
                            class="w-full flex items-center gap-3 md:gap-4 bg-zinc-900 border border-zinc-800 rounded-lg p-3 md:p-4 hover:bg-zinc-800/50 text-left"
                        >
                            <Artwork src={api.getArtworkUrl(item.song.id)} class="w-10 h-10 md:w-12 md:h-12 rounded" />
                            <div class="flex-1 min-w-0">
                                <div class="font-medium truncate {player.currentSong?.id === item.song.id ? 'text-emerald-400' : ''}">
                                    {item.song.title}
                                </div>
                                <div class="text-sm text-zinc-400 truncate">
                                    {getArtistNames(item.song)} • {timeAgo(item.played_at)}
                                </div>
                            </div>
                            {#if item.source}
                                <div class="hidden sm:block text-xs px-2 py-0.5 rounded-full bg-zinc-800 text-zinc-400">
                                    {item.source}
                                </div>
                            {/if}
                            <div class="text-xs md:text-sm text-zinc-500 shrink-0">
                                {Math.round(item.completion_rate * 100)}%<span class="hidden sm:inline"> played</span>
                            </div>
                        </button>
                    </li>
                {/each}
            </ul>
        {:else}
            <div class="text-center py-12 text-zinc-500">
                <p>No listening history yet</p>
                <p class="text-sm mt-1">
                    Start playing music to see your history!
                </p>
            </div>
        {/if}
    {:else if activeTab === "streaks"}
        <div class="grid md:grid-cols-2 gap-6">
            <div class="bg-gradient-to-br from-orange-900/50 to-red-900/50 border border-orange-500/30 rounded-2xl p-8">
                <div class="flex items-center gap-3 mb-4">
                    <Flame class="text-orange-400" size={28} />
                    <span class="text-zinc-400">Current Streak</span>
                </div>
                <div class="text-5xl font-bold text-orange-400">
                    {insights.current_streak || 0}
                </div>
                <p class="text-zinc-400 mt-2">days in a row</p>
            </div>

            <div class="bg-zinc-900 border border-zinc-800 rounded-2xl p-8">
                <div class="flex items-center gap-3 mb-4">
                    <Flame class="text-red-400" size={28} />
                    <span class="text-zinc-400">Longest Streak</span>
                </div>
                <div class="text-5xl font-bold text-red-400">
                    {insights.longest_streak || 0}
                </div>
                <p class="text-zinc-400 mt-2">days</p>
            </div>
        </div>
    {/if}
</div>
