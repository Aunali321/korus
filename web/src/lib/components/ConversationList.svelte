<script lang="ts">
    import { onMount } from "svelte";
    import SquarePen from "@lucide/svelte/icons/square-pen";
    import Trash2 from "@lucide/svelte/icons/trash-2";
    import LoaderCircle from "@lucide/svelte/icons/loader-circle";
    import { ask } from "$lib/stores/ask.svelte";
    import { toast } from "$lib/stores/toast.svelte";
    import { timeAgo, type Conversation } from "$lib/types";

    let { onpick }: { onpick?: () => void } = $props();

    onMount(() => {
        if (!ask.listLoaded && !ask.listLoading) ask.loadConversations();
    });

    function startNew() {
        ask.newChat();
        onpick?.();
    }

    function pick(id: number) {
        if (id !== ask.conversationId) ask.open(id);
        onpick?.();
    }

    async function remove(conversation: Conversation) {
        if (!confirm(`Delete "${conversation.title || "Untitled"}"?`)) return;
        try {
            await ask.remove(conversation.id);
            toast.success("Conversation deleted");
        } catch {
            toast.error("Failed to delete conversation");
        }
    }
</script>

<div class="flex h-full min-h-0 flex-col">
    <div class="p-3">
        <button
            onclick={startNew}
            class="flex w-full items-center gap-2 rounded-lg border border-zinc-800 px-3 py-2 text-sm text-zinc-200 hover:bg-zinc-800"
        >
            <SquarePen size={16} />
            New chat
        </button>
    </div>

    <h2 class="px-5 pb-1 text-xs font-semibold uppercase tracking-wider text-zinc-500">History</h2>

    <div class="min-h-0 flex-1 overflow-y-auto scrollbar-thin px-2 pb-3">
        {#if ask.conversations.length > 0}
            <ul class="space-y-0.5">
                {#each ask.conversations as conversation (conversation.id)}
                    {@const active = conversation.id === ask.conversationId}
                    <li class="item relative rounded-lg {active ? 'bg-zinc-800' : 'hover:bg-zinc-900'}">
                        <button
                            onclick={() => pick(conversation.id)}
                            aria-current={active ? "true" : undefined}
                            class="block w-full rounded-lg py-2 pl-3 pr-10 text-left"
                        >
                            <span class="block truncate text-sm {active ? 'text-white' : 'text-zinc-300'}">
                                {conversation.title || "Untitled"}
                            </span>
                            <span class="block text-xs text-zinc-500">{timeAgo(conversation.updated_at)}</span>
                        </button>
                        <button
                            onclick={() => remove(conversation)}
                            aria-label="Delete {conversation.title || 'Untitled'}"
                            title="Delete"
                            class="delete absolute right-1 top-1/2 -translate-y-1/2 rounded-full p-2 text-zinc-500 hover:bg-zinc-700 hover:text-red-400"
                        >
                            <Trash2 size={15} />
                        </button>
                    </li>
                {/each}
            </ul>
        {:else if ask.listError}
            <div class="space-y-3 px-3 py-6 text-center text-sm text-zinc-500">
                <p>{ask.listError}</p>
                <button
                    onclick={ask.loadConversations}
                    class="rounded-full bg-zinc-800 px-4 py-1.5 text-zinc-100 hover:bg-zinc-700"
                >
                    Try again
                </button>
            </div>
        {:else if ask.listLoading || !ask.listLoaded}
            <div role="status" class="flex items-center justify-center gap-2 py-6 text-sm text-zinc-400">
                <LoaderCircle size={16} class="animate-spin" />
                Loading conversations...
            </div>
        {:else}
            <p class="px-3 py-6 text-center text-sm text-zinc-500">No conversations yet</p>
        {/if}
    </div>
</div>

<style>
    @media (hover: hover) {
        .item .delete {
            opacity: 0;
        }
        .item:hover .delete,
        .item .delete:focus-visible {
            opacity: 1;
        }
    }
</style>
