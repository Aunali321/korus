// Holds the Ask chat at module scope so a reply keeps streaming, and the
// transcript survives, across client-side navigation.
import { api } from '$lib/api';
import { streamChat, runAction, type ChatAction, type ChatEvent, type UINode } from '$lib/ai';
import type { Conversation, ConversationMessage } from '$lib/types';
import { player } from './player.svelte';

export type AskPart =
	| { kind: 'text'; text: string }
	| { kind: 'ui'; spec: UINode }
	| { kind: 'action'; label: string }
	| { kind: 'tool'; label: string }
	| { kind: 'error'; text: string }
	| { kind: 'stopped' };

export type AskMsg = { role: 'user' | 'assistant'; parts: AskPart[] };

const TOOL_LABELS: Record<string, string> = {
	search_library: 'Searched the library',
	get_details: 'Looked up the details',
	my_library: 'Checked your listening',
	get_player: 'Checked the player',
	get_listening_stats: 'Pulled your stats',
};

function actionLabel(ev: ChatAction): string {
	const n = ev.songs?.length ?? 0;
	const songs = `${n} song${n === 1 ? '' : 's'}`;
	switch (ev.action) {
		case 'play':
			if (ev.mode === 'next') return `Queued ${songs} next`;
			if (ev.mode === 'end') return `Added ${songs} to the end`;
			return `Playing ${songs}`;
		case 'set_queue':
			return n === 0 ? 'Cleared the queue' : `Set the queue to ${songs}`;
		case 'playback_control':
			return `Playback: ${ev.control?.replace(/_/g, ' ')}`;
		case 'playlist_created':
			return 'Created a playlist';
		case 'playlist_updated':
			return 'Updated a playlist';
		case 'favorite_changed':
			if (ev.entity === 'artist') return ev.on ? 'Followed the artist' : 'Unfollowed the artist';
			return ev.on ? `Liked the ${ev.entity}` : `Unliked the ${ev.entity}`;
	}
}

const toMessage = (m: ConversationMessage): AskMsg => ({
	role: m.role,
	parts: [{ kind: 'text', text: m.content }],
});

function createAskStore() {
	let messages = $state<AskMsg[]>([]);
	let conversationId = $state(0);
	let busy = $state(false);
	let opening = $state(false);
	let openFailed = $state(false);
	let controller: AbortController | null = null;

	let conversations = $state.raw<Conversation[]>([]);
	let listLoaded = $state(false);
	let listLoading = $state(false);
	let listError = $state<string | null>(null);

	async function loadConversations() {
		listLoading = true;
		listError = null;
		try {
			({ conversations } = await api.getConversations());
			listLoaded = true;
		} catch (err) {
			listError = err instanceof Error ? err.message : "Couldn't load conversations";
		} finally {
			listLoading = false;
		}
	}

	function stop() {
		controller?.abort();
		controller = null;
	}

	async function send(text: string) {
		text = text.trim();
		if (!text || busy) return;
		busy = true;
		messages.push({ role: 'user', parts: [{ kind: 'text', text }] });
		messages.push({ role: 'assistant', parts: [] });
		const reply = messages[messages.length - 1];
		const current = (controller = new AbortController());

		const pushText = (delta: string) => {
			const last = reply.parts[reply.parts.length - 1];
			if (last?.kind === 'text') last.text += delta;
			else reply.parts.push({ kind: 'text', text: delta });
		};

		const onEvent = (ev: ChatEvent) => {
			switch (ev.type) {
				case 'conversation':
				case 'done':
					conversationId = ev.conversation_id;
					break;
				case 'text':
					pushText(ev.delta);
					break;
				case 'tool':
					if (ev.phase === 'start' && ev.name in TOOL_LABELS) {
						reply.parts.push({ kind: 'tool', label: TOOL_LABELS[ev.name] });
					}
					break;
				case 'ui':
					reply.parts.push({ kind: 'ui', spec: ev.spec });
					break;
				case 'action':
					runAction(ev);
					reply.parts.push({ kind: 'action', label: actionLabel(ev) });
					break;
				case 'error':
					reply.parts.push({ kind: 'error', text: ev.message });
					break;
			}
		};

		try {
			await streamChat(
				text,
				conversationId,
				onEvent,
				{
					now_playing_id: player.currentSong?.id ?? 0,
					queue_ids: player.upcoming.map((e) => e.song.id),
					shuffle: player.shuffle,
					repeat: player.repeat,
				},
				current.signal,
			);
		} catch (e) {
			if (current.signal.aborted) reply.parts.push({ kind: 'stopped' });
			else reply.parts.push({ kind: 'error', text: e instanceof Error ? e.message : 'Something went wrong.' });
		} finally {
			if (controller === current) controller = null;
			busy = false;
		}
		// The reply moves its conversation to the top, or adds a new one.
		if (listLoaded) loadConversations();
	}

	// clear leaves the conversation on screen. A reply still streaming is
	// stopped; the server keeps what it had sent.
	function clear() {
		stop();
		messages = [];
		conversationId = 0;
		openFailed = false;
	}

	async function open(id: number) {
		clear();
		conversationId = id;
		opening = true;
		try {
			const res = await api.getConversation(id);
			if (conversationId === id) messages = res.messages.map(toMessage);
		} catch {
			if (conversationId === id) openFailed = true;
		} finally {
			if (conversationId === id) opening = false;
		}
	}

	async function remove(id: number) {
		await api.deleteConversation(id);
		conversations = conversations.filter((c) => c.id !== id);
		if (conversationId === id) clear();
	}

	return {
		get messages() { return messages; },
		get conversationId() { return conversationId; },
		get busy() { return busy; },
		get opening() { return opening; },
		get openFailed() { return openFailed; },
		get conversations() { return conversations; },
		get listLoaded() { return listLoaded; },
		get listLoading() { return listLoading; },
		get listError() { return listError; },
		send,
		stop,
		open,
		remove,
		newChat: clear,
		loadConversations,
		reset() {
			clear();
			conversations = [];
			listLoaded = false;
			listError = null;
		},
	};
}

export const ask = createAskStore();
