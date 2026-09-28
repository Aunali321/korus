<script lang="ts">
	import { fly, fade } from 'svelte/transition';
	import { cubicOut } from 'svelte/easing';
	import Send from '@lucide/svelte/icons/send';
	import Square from '@lucide/svelte/icons/square';
	import Sparkles from '@lucide/svelte/icons/sparkles';
	import History from '@lucide/svelte/icons/history';
	import SquarePen from '@lucide/svelte/icons/square-pen';
	import Check from '@lucide/svelte/icons/check';
	import CircleAlert from '@lucide/svelte/icons/circle-alert';
	import LoaderCircle from '@lucide/svelte/icons/loader-circle';
	import X from '@lucide/svelte/icons/x';
	import { ask } from '$lib/stores/ask.svelte';
	import { modal } from '$lib/modal';
	import SpecRenderer from '$lib/components/SpecRenderer.svelte';
	import ConversationList from '$lib/components/ConversationList.svelte';

	const suggestions = [
		'Build me an upbeat playlist for working out',
		'Play something mellow',
		"Add songs similar to what's playing",
		'What have I been listening to lately?',
	];

	let input = $state('');
	let showHistory = $state(false);
	// Whether the transcript follows new content: true until the reader
	// scrolls up, and again once they return to the end.
	let pinned = true;

	const title = $derived(
		ask.conversations.find((c) => c.id === ask.conversationId)?.title || (ask.conversationId ? 'Chat' : 'New chat'),
	);

	$effect(() => {
		void ask.conversationId;
		pinned = true;
	});

	function send(text: string) {
		if (!text.trim() || ask.busy) return;
		input = '';
		pinned = true;
		ask.send(text);
	}

	function follow(content: HTMLElement) {
		const scroller = content.parentElement!;
		const onscroll = () => {
			pinned = scroller.scrollHeight - scroller.scrollTop - scroller.clientHeight < 48;
		};
		const observer = new ResizeObserver(() => {
			if (pinned) scroller.scrollTop = scroller.scrollHeight;
		});
		scroller.addEventListener('scroll', onscroll, { passive: true });
		observer.observe(content);
		return () => {
			observer.disconnect();
			scroller.removeEventListener('scroll', onscroll);
		};
	}

	const closeHistory = () => (showHistory = false);
</script>

<div class="flex min-h-0 flex-1">
	<aside aria-label="Conversations" class="hidden w-72 shrink-0 border-r border-zinc-800 bg-zinc-950/40 lg:block">
		<ConversationList />
	</aside>

	<section aria-label="Chat" class="flex min-w-0 flex-1 flex-col">
		<div class="flex items-center gap-1 border-b border-zinc-800 px-2 py-2 lg:px-6">
			<button
				onclick={() => (showHistory = true)}
				aria-label="Conversation history"
				aria-expanded={showHistory}
				class="rounded-lg p-2 text-zinc-400 hover:bg-zinc-800 hover:text-zinc-100 lg:hidden"
			>
				<History size={20} />
			</button>
			<h1 class="min-w-0 flex-1 truncate px-1 text-sm font-medium text-zinc-300">{title}</h1>
			<button
				onclick={ask.newChat}
				disabled={ask.messages.length === 0 && ask.conversationId === 0}
				aria-label="New chat"
				title="New chat"
				class="rounded-lg p-2 text-zinc-400 hover:bg-zinc-800 hover:text-zinc-100 disabled:opacity-40 disabled:hover:bg-transparent lg:hidden"
			>
				<SquarePen size={20} />
			</button>
		</div>

		<div class="min-h-0 flex-1 overflow-y-auto px-4 py-6">
			<div {@attach follow} class="mx-auto max-w-2xl space-y-6">
				{#if ask.opening}
					<div role="status" class="flex items-center justify-center gap-2 pt-16 text-zinc-400">
						<LoaderCircle size={18} class="animate-spin" />
						Loading conversation...
					</div>
				{:else if ask.openFailed}
					<div class="space-y-3 pt-16 text-center text-zinc-500">
						<p>Couldn't load this conversation</p>
						<button
							onclick={() => ask.open(ask.conversationId)}
							class="rounded-full bg-zinc-800 px-4 py-1.5 text-sm text-zinc-100 hover:bg-zinc-700"
						>
							Try again
						</button>
					</div>
				{:else if ask.messages.length === 0}
					<div
						class="flex flex-col items-center gap-6 pt-10 text-center md:pt-16"
						in:fly={{ y: 20, duration: 400, easing: cubicOut }}
					>
						<div class="grid h-14 w-14 place-items-center rounded-2xl bg-emerald-500/15 text-emerald-400">
							<Sparkles class="h-7 w-7" />
						</div>
						<div>
							<h2 class="text-2xl font-bold text-white">Ask your library</h2>
							<p class="mt-1 text-zinc-400">Build playlists, play music, explore your stats. Just ask.</p>
						</div>
						<div class="grid w-full gap-2 sm:grid-cols-2">
							{#each suggestions as s (s)}
								<button
									onclick={() => send(s)}
									class="rounded-xl border border-zinc-800 bg-zinc-900/50 px-4 py-3 text-left text-sm text-zinc-300 transition-colors hover:border-zinc-700 hover:bg-zinc-800/60"
								>
									{s}
								</button>
							{/each}
						</div>
					</div>
				{/if}

				{#each ask.messages as m, mi (mi)}
					<div
						in:fly={{ y: 12, duration: 300, easing: cubicOut }}
						class="flex {m.role === 'user' ? 'justify-end' : 'justify-start'}"
					>
						<div class={m.role === 'user' ? 'max-w-[80%] rounded-2xl bg-emerald-600 px-4 py-2 text-white' : 'w-full space-y-2'}>
							{#each m.parts as part, pi (pi)}
								{#if part.kind === 'text'}
									{#if part.text.trim()}
										<div class={m.role === 'user' ? 'whitespace-pre-wrap' : 'whitespace-pre-wrap leading-relaxed text-zinc-200'}>
											{part.text}
										</div>
									{/if}
								{:else if part.kind === 'tool'}
									<div class="flex items-center gap-2 text-xs text-zinc-500">
										<span class="h-1 w-1 rounded-full bg-zinc-600"></span>
										{part.label}
									</div>
								{:else if part.kind === 'ui'}
									<div class="rounded-2xl border border-zinc-800 bg-zinc-900/40 p-4">
										<SpecRenderer node={part.spec} />
									</div>
								{:else if part.kind === 'action'}
									<div class="inline-flex items-center gap-1.5 rounded-full bg-emerald-500/15 px-3 py-1 text-xs font-medium text-emerald-300">
										<Check size={14} />
										{part.label}
									</div>
								{:else if part.kind === 'error'}
									<div role="alert" class="flex items-start gap-2 text-sm text-red-300">
										<CircleAlert size={16} class="mt-0.5 shrink-0" />
										{part.text}
									</div>
								{:else if part.kind === 'stopped'}
									<div class="text-xs text-zinc-500">Stopped</div>
								{/if}
							{/each}

							{#if m.role === 'assistant' && mi === ask.messages.length - 1 && ask.busy}
								<div role="status" aria-label="Replying" class="flex items-center gap-1 pt-1">
									<span class="h-1.5 w-1.5 animate-bounce rounded-full bg-zinc-500"></span>
									<span class="h-1.5 w-1.5 animate-bounce rounded-full bg-zinc-500 [animation-delay:120ms]"></span>
									<span class="h-1.5 w-1.5 animate-bounce rounded-full bg-zinc-500 [animation-delay:240ms]"></span>
								</div>
							{/if}
						</div>
					</div>
				{/each}
			</div>
		</div>

		<div class="border-t border-zinc-800 bg-zinc-950/80 px-4 py-3 backdrop-blur">
			<form
				class="mx-auto flex max-w-2xl items-end gap-2"
				onsubmit={(e) => {
					e.preventDefault();
					send(input);
				}}
			>
				<textarea
					bind:value={input}
					rows="1"
					aria-label="Message"
					placeholder="Ask anything about your music…"
					onkeydown={(e) => {
						e.stopPropagation();
						if (e.key === 'Enter' && !e.shiftKey) {
							e.preventDefault();
							send(input);
						}
					}}
					class="max-h-32 flex-1 resize-none rounded-xl border border-zinc-800 bg-zinc-900 px-4 py-2.5 text-sm text-white placeholder-zinc-500 focus:border-emerald-600 focus:outline-none"
				></textarea>
				{#if ask.busy}
					<button
						type="button"
						onclick={ask.stop}
						class="grid h-10 w-10 shrink-0 place-items-center rounded-xl bg-zinc-100 text-black transition-colors hover:bg-white"
						aria-label="Stop reply"
						title="Stop"
					>
						<Square size={16} fill="currentColor" />
					</button>
				{:else}
					<button
						type="submit"
						disabled={!input.trim()}
						class="grid h-10 w-10 shrink-0 place-items-center rounded-xl bg-emerald-600 text-white transition-colors hover:bg-emerald-500 disabled:opacity-40"
						aria-label="Send"
					>
						<Send class="h-5 w-5" />
					</button>
				{/if}
			</form>
		</div>
	</section>
</div>

{#if showHistory}
	<button
		transition:fade={{ duration: 200 }}
		onclick={closeHistory}
		aria-label="Close history"
		tabindex="-1"
		class="fixed inset-0 z-50 bg-black/50 lg:hidden"
	></button>
	<div
		role="dialog"
		aria-modal="true"
		aria-labelledby="history-title"
		{@attach modal(closeHistory)}
		transition:fly={{ x: -320, duration: 360, easing: cubicOut }}
		class="fixed inset-y-0 left-0 z-50 flex w-80 max-w-[85vw] flex-col border-r border-zinc-800 bg-zinc-950 lg:hidden"
	>
		<div class="flex items-center justify-between border-b border-zinc-800 px-4 py-3">
			<h2 id="history-title" class="font-semibold">Conversations</h2>
			<button onclick={closeHistory} aria-label="Close history" class="rounded-lg p-2 hover:bg-zinc-800">
				<X size={20} />
			</button>
		</div>
		<div class="min-h-0 flex-1">
			<ConversationList onpick={closeHistory} />
		</div>
	</div>
{/if}
