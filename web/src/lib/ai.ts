import { api, apiError, ApiError, authorizedFetch } from './api';
import { player } from './stores/player.svelte';
import { favorites } from './stores/favorites.svelte';
import { playlists } from './stores/playlists.svelte';
import { toast } from './stores/toast.svelte';
import type { Song } from './types';

export interface UINode {
	type?: string;
	props?: Record<string, any>;
	children?: UINode[];
}

export type ChatAction = {
	type: 'action';
	action: 'play' | 'set_queue' | 'playback_control' | 'playlist_created' | 'playlist_updated' | 'favorite_changed';
	songs?: Song[];
	mode?: 'now' | 'next' | 'end';
	playlist_id?: number;
	control?: string;
	entity?: 'song' | 'album' | 'artist';
	entity_id?: number;
	on?: boolean;
};

// The conversation event always comes first, so a reply cancelled part way
// still belongs to a known conversation.
export type ChatEvent =
	| { type: 'conversation'; conversation_id: number }
	| { type: 'text'; delta: string }
	| { type: 'tool'; name: string; phase: 'start' | 'end' }
	| { type: 'ui'; spec: UINode }
	| ChatAction
	| { type: 'done'; conversation_id: number }
	| { type: 'error'; message: string };

export interface PlayerContext {
	now_playing_id: number;
	// Upcoming songs only: the current one is reported separately, and
	// set_queue replaces exactly this list.
	queue_ids: number[];
	shuffle: boolean;
	repeat: string;
}

// streamChat POSTs a message and parses the SSE response, invoking onEvent for
// each event as it arrives.
export async function streamChat(
	message: string,
	conversationId: number,
	onEvent: (e: ChatEvent) => void,
	player: PlayerContext,
	signal: AbortSignal,
): Promise<void> {
	const res = await authorizedFetch('/ai/chat', {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ message, conversation_id: conversationId, ...player }),
		signal,
	});
	if (!res.ok || !res.body) throw await apiError(res);

	const reader = res.body.getReader();
	const decoder = new TextDecoder();
	let buf = '';
	for (;;) {
		const { done, value } = await reader.read();
		if (done) break;
		buf += decoder.decode(value, { stream: true });
		let idx: number;
		while ((idx = buf.indexOf('\n\n')) >= 0) {
			const block = buf.slice(0, idx);
			buf = buf.slice(idx + 2);
			const line = block.split('\n').find((l) => l.startsWith('data:'));
			if (line) onEvent(JSON.parse(line.slice(5).trim()));
		}
	}
}

// resolveSongs fetches full Song objects for the given IDs (UI specs only carry
// brief song data; playback needs the full object). Songs gone from the
// library are left out.
async function resolveSongs(ids: number[]): Promise<Song[]> {
	const songs = await Promise.all(
		ids.map((id) =>
			api.getSong(id).catch((err) => {
				if (err instanceof ApiError && err.status === 404) return null;
				throw err;
			}),
		),
	);
	return songs.filter((s) => s !== null);
}

async function withSongs(ids: number[], use: (songs: Song[]) => void): Promise<void> {
	let songs: Song[];
	try {
		songs = await resolveSongs(ids);
	} catch {
		toast.error("Couldn't load those songs");
		return;
	}
	if (songs.length) use(songs);
}

export const playSongIds = (ids: number[]) => withSongs(ids, (songs) => player.playQueue(songs));

export const enqueueSongIds = (ids: number[], position: 'next' | 'end' = 'end') =>
	withSongs(ids, (songs) => player.enqueue(songs, position));

// runAction applies a chat action event (whose song payloads are already full
// Song objects, resolved server-side) to the player and the stores it changed.
export function runAction(ev: ChatAction): void {
	switch (ev.action) {
		case 'play':
			if (!ev.songs?.length) break;
			if (ev.mode === 'next' || ev.mode === 'end') player.enqueue(ev.songs, ev.mode);
			else player.playQueue(ev.songs);
			break;
		case 'set_queue':
			player.setUpcoming(ev.songs ?? []);
			break;
		case 'playback_control':
			runPlaybackControl(ev.control);
			break;
		case 'playlist_created':
		case 'playlist_updated':
			if (ev.playlist_id) playlists.songsChanged(ev.playlist_id);
			break;
		case 'favorite_changed':
			if (ev.entity && ev.entity_id) favorites.applyRemote(ev.entity, ev.entity_id, ev.on ?? true);
			break;
	}
}

function runPlaybackControl(control?: string): void {
	switch (control) {
		case 'pause':
			player.pause();
			break;
		case 'resume':
			player.play();
			break;
		case 'stop':
			player.stop();
			break;
		case 'next':
			player.next();
			break;
		case 'previous':
			player.prev();
			break;
		case 'shuffle_on':
			player.setShuffle(true);
			break;
		case 'shuffle_off':
			player.setShuffle(false);
			break;
		case 'repeat_off':
			player.setRepeat('off');
			break;
		case 'repeat_one':
			player.setRepeat('one');
			break;
		case 'repeat_all':
			player.setRepeat('all');
			break;
	}
}
