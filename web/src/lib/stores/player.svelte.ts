import type Hls from 'hls.js';
import type { PlayerState, QueueEntry, RepeatMode, SavedPlayerState, Song } from '$lib/types';
import { api, getAccessToken, getApiUrl } from '$lib/api';
import { settings } from './settings.svelte';
import { homeCache, statsCache } from './pageData.svelte';

const VOLUME_KEY = 'korus_volume';
const SAVE_INTERVAL = 30000;
const MIN_LISTEN_SECONDS = 30;
const DEFAULT_VOLUME = 0.7;

let nextKey = 0;

function entry(song: Song): QueueEntry {
    return { key: nextKey++, song };
}

function createPlayerStore() {
    let queue = $state.raw<QueueEntry[]>([]);
    let originalQueue: QueueEntry[] = [];
    let queueIndex = $state(0);
    const current = $derived<QueueEntry | null>(queue[queueIndex] ?? null);
    const currentSong = $derived(current?.song ?? null);
    let isPlaying = $state(false);
    let isBuffering = $state(false);
    let volume = $state(DEFAULT_VOLUME);
    let unmutedVolume = DEFAULT_VOLUME;
    let progress = $state(0);
    let duration = $state(0);
    let radioLoading = $state(false);
    let audio: HTMLAudioElement | null = null;
    let hls: Hls | null = null;
    let listenedMs = 0;
    let listeningSince: number | null = null;
    let recoveringKey: number | null = null;
    let mediaTokenExpiresAt = 0;
    let loadGeneration = 0;
    let initialized = $state(false);
    
    let saveTimeout: ReturnType<typeof setTimeout> | null = null;
    let lastSaveTime = 0;
    let periodicSaveInterval: ReturnType<typeof setInterval> | null = null;
    let globalListenersAdded = false;

    function loadVolumeLocal() {
        if (typeof localStorage === 'undefined') return;
        try {
            const stored = localStorage.getItem(VOLUME_KEY);
            if (stored) volume = parseFloat(stored);
            if (volume > 0) unmutedVolume = volume;
        } catch {}
    }

    function saveVolumeLocal() {
        if (typeof localStorage === 'undefined') return;
        localStorage.setItem(VOLUME_KEY, String(volume));
    }

    function getStateData(): SavedPlayerState {
        return {
            current_song_id: currentSong?.id ?? null,
            queue: queue.map((e) => e.song.id),
            queue_index: queueIndex,
            progress: audio?.currentTime ?? progress,
        };
    }

    function saveStateDebounced() {
        const now = Date.now();
        if (now - lastSaveTime < 5000) {
            if (saveTimeout) clearTimeout(saveTimeout);
            saveTimeout = setTimeout(() => {
                syncStateToServer();
            }, 5000);
            return;
        }
        
        syncStateToServer();
    }

    async function syncStateToServer() {
        lastSaveTime = Date.now();
        try {
            await api.savePlayerState(getStateData());
        } catch (err) {
            console.error('Failed to sync player state:', err);
        }
    }

    async function loadState() {
        if (initialized) return;
        loadVolumeLocal();
        try {
            restoreState(await api.getPlayerState());
        } catch (err) {
            console.error('Failed to load player state:', err);
        }
        initialized = true;
    }

    function restoreState(state: PlayerState) {
        const song = state.songs[state.queue_index];
        if (!song) return;

        queue = state.songs.map(entry);
        originalQueue = queue;
        queueIndex = state.queue_index;

        initAudio();
        duration = song.duration || 0;
        progress = state.progress || 0;
        loadSong(song, state.progress, false);
    }

    function startListening() {
        listeningSince ??= performance.now();
    }

    function stopListening() {
        if (listeningSince === null) return;
        listenedMs += performance.now() - listeningSince;
        listeningSince = null;
    }

    function recordHistory() {
        const listening = listeningSince !== null;
        stopListening();
        const listenedSeconds = Math.floor(listenedMs / 1000);
        listenedMs = 0;
        if (listening) startListening();

        if (!currentSong || listenedSeconds < MIN_LISTEN_SECONDS) return;
        const totalDuration = duration || currentSong.duration || 0;
        const completionRate = totalDuration > 0 ? Math.min(listenedSeconds / totalDuration, 1) : 0;
        api.recordPlay(currentSong.id, listenedSeconds, completionRate, 'web')
            .then(() => {
                statsCache.invalidate();
                homeCache.invalidate();
            })
            .catch(err => console.error('Failed to record play:', err));
    }

    function destroyHls() {
        if (hls) {
            hls.destroy();
            hls = null;
        }
    }

    function initAudio() {
        if (typeof window === 'undefined') return;
        if (audio) return;

        audio = new Audio();
        audio.volume = volume;

        if (!globalListenersAdded) {
            globalListenersAdded = true;

            window.addEventListener('beforeunload', () => {
                recordHistory();
                const data = JSON.stringify(getStateData());
                const token = getAccessToken();
                const url = `${getApiUrl()}/player/state${token ? `?token=${token}` : ''}`;
                navigator.sendBeacon(url, new Blob([data], { type: 'application/json' }));
            });
        }

        if (periodicSaveInterval) clearInterval(periodicSaveInterval);
        periodicSaveInterval = setInterval(() => {
            if (isPlaying) {
                saveStateDebounced();
            }
        }, SAVE_INTERVAL);

        audio.addEventListener('timeupdate', () => {
            progress = audio!.currentTime;
        });

        audio.addEventListener('durationchange', () => {
            if (audio!.duration && isFinite(audio!.duration)) {
                duration = audio!.duration;
            }
            updatePositionState();
        });

        audio.addEventListener('waiting', () => {
            isBuffering = true;
            stopListening();
        });

        audio.addEventListener('canplay', () => {
            isBuffering = false;
        });

        audio.addEventListener('error', () => {
            console.error('Audio error:', audio?.error);
            isBuffering = false;
            stopListening();
            if (!hls) recoverOrSkip();
        });

        audio.addEventListener('ended', () => {
            recordHistory();
            if (settings.repeat === 'one') {
                audio!.currentTime = 0;
                audio!.play();
            } else {
                next();
            }
        });

        audio.addEventListener('play', () => {
            isPlaying = true;
            isBuffering = false;
            updatePositionState();
        });

        audio.addEventListener('playing', () => {
            startListening();
            recoveringKey = null;
        });

        audio.addEventListener('pause', () => {
            isPlaying = false;
            stopListening();
            updatePositionState();
            saveStateDebounced();
        });

        audio.addEventListener('seeked', () => {
            updatePositionState();
        });

        setupMediaSession();
    }

    async function initHls(manifestUrl: string, startPosition?: number) {
        if (!audio) return;

        destroyHls();

        const { default: HlsLib } = await import('hls.js');

        if (HlsLib.isSupported()) {
            hls = new HlsLib({
                maxBufferLength: 60,
                maxMaxBufferLength: 120,
                startLevel: 0,
                autoStartLoad: true,
                fragLoadingMaxRetry: 5,
                manifestLoadingMaxRetry: 5,
                levelLoadingMaxRetry: 5,
            });

            hls.loadSource(manifestUrl);
            hls.attachMedia(audio);

            hls.on(HlsLib.Events.MANIFEST_PARSED, () => {
                if (startPosition && startPosition > 0) {
                    audio!.currentTime = startPosition;
                }
            });

            hls.on(HlsLib.Events.ERROR, (_, data) => {
                console.error('HLS error:', data);
                if (data.fatal) recoverOrSkip();
            });

            hls.on(HlsLib.Events.FRAG_BUFFERED, () => {
                isBuffering = false;
            });

        } else if (audio.canPlayType('application/vnd.apple.mpegurl')) {
            // Native HLS support (Safari)
            audio.src = manifestUrl;
            if (startPosition && startPosition > 0) {
                audio.addEventListener('loadedmetadata', () => {
                    audio!.currentTime = startPosition;
                }, { once: true });
            }
        } else {
            console.error('HLS is not supported in this browser');
        }
    }

    // A load that fails after the song's media token expired is retried with a
    // fresh token from the same position. Any other failure skips the track.
    function recoverOrSkip() {
        if (!current) return;
        if (recoveringKey === current.key || mediaTokenExpiresAt > Date.now()) {
            recoveringKey = null;
            destroyHls();
            next();
            return;
        }
        recoveringKey = current.key;
        loadSong(current.song, audio?.currentTime ?? 0);
    }

    function updatePositionState() {
        if (typeof navigator === 'undefined' || !('mediaSession' in navigator) || !audio) return;
        if (!duration || !isFinite(duration)) return;
        navigator.mediaSession.setPositionState({
            duration,
            playbackRate: audio.playbackRate,
            position: Math.min(audio.currentTime, duration),
        });
    }

    function setupMediaSession() {
        if (typeof navigator === 'undefined' || !('mediaSession' in navigator)) return;

        navigator.mediaSession.setActionHandler('play', () => {
            audio?.play().catch(console.error);
        });

        navigator.mediaSession.setActionHandler('pause', () => {
            audio?.pause();
        });

        navigator.mediaSession.setActionHandler('previoustrack', () => {
            prev();
        });

        navigator.mediaSession.setActionHandler('nexttrack', () => {
            next();
        });

        navigator.mediaSession.setActionHandler('seekto', (details) => {
            if (audio && details.seekTime !== undefined) {
                audio.currentTime = details.seekTime;
            }
        });

        navigator.mediaSession.setActionHandler('seekbackward', (details) => {
            if (audio) {
                audio.currentTime = Math.max(0, audio.currentTime - (details.seekOffset || 10));
            }
        });

        navigator.mediaSession.setActionHandler('seekforward', (details) => {
            if (audio) {
                audio.currentTime = Math.min(duration, audio.currentTime + (details.seekOffset || 10));
            }
        });
    }

    function updateMediaSessionMetadata(song: Song) {
        if (typeof navigator === 'undefined' || !('mediaSession' in navigator)) return;

        const artwork = api.getArtworkUrl(song.id);
        navigator.mediaSession.metadata = new MediaMetadata({
            title: song.title,
            artist: song.artists?.map(a => a.name).join(', ') || 'Unknown Artist',
            album: song.album?.title || 'Unknown Album',
            artwork: [
                { src: artwork, sizes: '512x512', type: 'image/jpeg' },
            ],
        });
    }

    async function loadSong(song: Song, startPosition = 0, autoplay = true) {
        initAudio();
        if (!audio) return;

        const generation = ++loadGeneration;
        duration = song.duration || 0;
        progress = startPosition;
        isBuffering = true;
        updateMediaSessionMetadata(song);

        let media;
        try {
            media = await api.getMediaToken(song.id);
        } catch (err) {
            console.error('Failed to authorize stream:', err);
            isBuffering = false;
            return;
        }
        if (generation !== loadGeneration) return;
        mediaTokenExpiresAt = Date.parse(media.expires_at);

        const { format, bitrate } = settings.getStreamParams();
        if (!format) {
            destroyHls();
            audio.src = api.getOriginalStreamUrl(song.id, media.token);
            if (startPosition > 0) {
                audio.addEventListener('loadedmetadata', () => {
                    audio!.currentTime = startPosition;
                }, { once: true });
            }
        } else {
            await initHls(api.getStreamUrl(song.id, media.token, format, bitrate), startPosition);
        }
        if (autoplay && generation === loadGeneration) audio.play().catch(console.error);
    }

    // shuffled puts the entry at `first` in front of the rest in random order.
    function shuffled(entries: QueueEntry[], first: number): QueueEntry[] {
        const rest = entries.filter((_, i) => i !== first);
        for (let i = rest.length - 1; i > 0; i--) {
            const j = Math.floor(Math.random() * (i + 1));
            [rest[i], rest[j]] = [rest[j], rest[i]];
        }
        return [entries[first], ...rest];
    }

    // start replaces the queue and plays from `index`. The original order is
    // kept for turning shuffle off later.
    function start(entries: QueueEntry[], index: number, shuffle: boolean) {
        recordHistory();
        originalQueue = entries;
        queue = shuffle ? shuffled(entries, index) : entries;
        queueIndex = shuffle ? 0 : index;
        loadSong(queue[queueIndex].song);
        saveStateDebounced();
    }

    function play(song?: Song, songs?: Song[]) {
        initAudio();
        if (!audio) return;
        if (song) {
            const list = songs ?? [song];
            playQueue(list, list.findIndex((s) => s.id === song.id));
            return;
        }
        audio.play().catch(console.error);
    }

    function pause() {
        audio?.pause();
    }

    function toggle() {
        if (isPlaying) pause();
        else play();
    }

    function next() {
        if (queue.length === 0) return;

        recordHistory();

        let nextIndex = queueIndex + 1;
        if (nextIndex >= queue.length) {
            if (settings.repeat === 'all') nextIndex = 0;
            else {
                pause();
                return;
            }
        }

        queueIndex = nextIndex;
        loadSong(queue[nextIndex].song);
        saveStateDebounced();
    }

    function prev() {
        if (queue.length === 0) return;

        recordHistory();

        if (audio && audio.currentTime > 3) {
            audio.currentTime = 0;
            return;
        }

        let prevIndex = queueIndex - 1;
        if (prevIndex < 0) {
            if (settings.repeat === 'all') prevIndex = queue.length - 1;
            else prevIndex = 0;
        }

        queueIndex = prevIndex;
        loadSong(queue[prevIndex].song);
        saveStateDebounced();
    }

    function seek(time: number) {
        if (audio) audio.currentTime = time;
    }

    function setVolume(v: number) {
        volume = v;
        if (v > 0) unmutedVolume = v;
        if (audio) audio.volume = v;
        saveVolumeLocal();
    }

    function toggleMute() {
        setVolume(volume > 0 ? 0 : unmutedVolume);
    }

    async function setShuffle(value: boolean) {
        if (settings.shuffle === value) return;
        await settings.setShuffle(value);
        const playing = current;
        if (!playing) return;

        if (settings.shuffle) {
            originalQueue = queue;
            queue = shuffled(queue, queueIndex);
            queueIndex = 0;
        } else {
            queue = originalQueue;
            queueIndex = queue.findIndex((e) => e.key === playing.key);
        }
        saveStateDebounced();
    }

    async function toggleShuffle() {
        await setShuffle(!settings.shuffle);
    }

    async function toggleRepeat() {
        await settings.toggleRepeat();
    }

    async function setRepeat(mode: RepeatMode) {
        await settings.setRepeat(mode);
    }

    // originalQueue mirrors every queue edit so that turning shuffle off
    // restores the edited order instead of the one the session started with.
    function enqueue(songs: Song[], position: 'next' | 'end' = 'end') {
        const added = songs.map(entry);
        const playing = current;
        if (!playing) {
            cue(added);
            return;
        }
        if (position === 'end') {
            queue = [...queue, ...added];
            originalQueue = [...originalQueue, ...added];
        } else {
            queue = queue.toSpliced(queueIndex + 1, 0, ...added);
            const at = originalQueue.findIndex((e) => e.key === playing.key);
            originalQueue = originalQueue.toSpliced(at + 1, 0, ...added);
        }
        saveStateDebounced();
    }

    function addToQueue(song: Song) {
        enqueue([song], 'end');
    }

    function playNext(song: Song) {
        enqueue([song], 'next');
    }

    // clearQueue drops everything but the song playing.
    function clearQueue() {
        setUpcoming([]);
    }

    // stop ends the session: nothing playing, nothing queued. Unlike reset it
    // keeps the store initialized, and it saves immediately so the server's
    // player_state stops reporting a song that is no longer playing.
    function stop() {
        recordHistory();
        destroyHls();
        if (audio) {
            audio.pause();
            audio.removeAttribute('src');
            audio.load();
        }
        queue = [];
        originalQueue = [];
        queueIndex = 0;
        isPlaying = false;
        isBuffering = false;
        progress = 0;
        duration = 0;
        syncStateToServer();
    }

    function playQueue(songs: Song[], startIndex = 0) {
        start(songs.map(entry), startIndex, settings.shuffle);
    }

    function playShuffled(songs: Song[]) {
        settings.setShuffle(true);
        start(songs.map(entry), Math.floor(Math.random() * songs.length), true);
    }

    async function startRadio(song: Song) {
        const seed = entry(song);
        start([seed], 0, false);
        radioLoading = true;
        try {
            const { songs: radioSongs } = await api.getRadio(song.id, 20);
            if (radioSongs.length > 0 && current === seed) {
                queue = [seed, ...radioSongs.filter((s) => s.id !== song.id).map(entry)];
                originalQueue = queue;
                saveStateDebounced();
            }
        } catch (err) {
            console.error('Failed to fetch radio songs:', err);
        } finally {
            radioLoading = false;
        }
    }

    function jumpTo(key: number) {
        const index = queue.findIndex((e) => e.key === key);
        if (index < 0) return;
        recordHistory();
        queueIndex = index;
        loadSong(queue[index].song);
        saveStateDebounced();
    }

    function removeFromQueue(key: number) {
        const index = queue.findIndex((e) => e.key === key);
        if (index < 0 || index === queueIndex) return;
        queue = queue.toSpliced(index, 1);
        originalQueue = originalQueue.filter((e) => e.key !== key);
        if (index < queueIndex) queueIndex--;
        saveStateDebounced();
    }

    // setUpcoming replaces everything after the current song with `songs`,
    // in that order, and makes it the order shuffle returns to.
    function setUpcoming(songs: Song[]) {
        if (!current) {
            cue(songs.map(entry));
            return;
        }
        const playing = current;
        queue = [playing, ...songs.filter((s) => s.id !== playing.song.id).map(entry)];
        queueIndex = 0;
        originalQueue = queue;
        saveStateDebounced();
    }

    // cue fills an empty player, ready to play from the first entry.
    function cue(entries: QueueEntry[]) {
        if (entries.length === 0) return;
        queue = entries;
        originalQueue = entries;
        queueIndex = 0;
        loadSong(entries[0].song, 0, false);
        saveStateDebounced();
    }

    function reset() {
        destroyHls();
        if (audio) {
            audio.pause();
            audio.src = '';
        }
        queue = [];
        originalQueue = [];
        queueIndex = 0;
        isPlaying = false;
        isBuffering = false;
        progress = 0;
        duration = 0;
        listenedMs = 0;
        listeningSince = null;
        recoveringKey = null;
        initialized = false;
        if (periodicSaveInterval) {
            clearInterval(periodicSaveInterval);
            periodicSaveInterval = null;
        }
    }

    loadVolumeLocal();

    return {
        get currentSong() { return currentSong; },
        get queue() { return queue; },
        get queueIndex() { return queueIndex; },
        get upcoming() { return queue.slice(queueIndex + 1); },
        get isPlaying() { return isPlaying; },
        get isBuffering() { return isBuffering; },
        get volume() { return volume; },
        get progress() { return progress; },
        get duration() { return duration; },
        get shuffle() { return settings.shuffle; },
        get repeat() { return settings.repeat; },
        get initialized() { return initialized; },
        get radioLoading() { return radioLoading; },
        play,
        pause,
        stop,
        toggle,
        next,
        prev,
        seek,
        setVolume,
        toggleMute,
        toggleShuffle,
        toggleRepeat,
        setShuffle,
        setRepeat,
        addToQueue,
        playNext,
        clearQueue,
        removeFromQueue,
        setUpcoming,
        enqueue,
        playQueue,
        jumpTo,
        playShuffled,
        startRadio,
        loadState,
        reset,
    };
}

export const player = createPlayerStore();
