<script lang="ts">
    import X from "@lucide/svelte/icons/x";
    import CheckCircle from "@lucide/svelte/icons/check-circle";
    import AlertCircle from "@lucide/svelte/icons/alert-circle";
    import Info from "@lucide/svelte/icons/info";
    import { fly, fade } from "svelte/transition";
    import { cubicOut } from "svelte/easing";
    import { flip } from "svelte/animate";
    import { toast, type Toast } from "$lib/stores/toast.svelte";

    const icons = {
        success: CheckCircle,
        error: AlertCircle,
        info: Info,
    };

    const colors = {
        success: "bg-emerald-500/20 border-emerald-500/50 text-emerald-400",
        error: "bg-red-500/20 border-red-500/50 text-red-400",
        info: "bg-blue-500/20 border-blue-500/50 text-blue-400",
    };
</script>

<div
    role="region"
    aria-label="Notifications"
    aria-live="polite"
    class="fixed bottom-28 inset-x-4 sm:left-auto z-50 flex flex-col items-end gap-2 pointer-events-none"
>
    {#each toast.toasts as t (t.id)}
        {@const Icon = icons[t.type]}
        <div
            in:fly={{ x: 24, duration: 320, easing: cubicOut }}
            out:fade={{ duration: 180 }}
            animate:flip={{ duration: 320 }}
            class="pointer-events-auto max-w-sm flex items-center gap-3 px-4 py-3 rounded-lg border backdrop-blur-sm shadow-lg shadow-black/30 {colors[
                t.type
            ]}"
        >
            <Icon size={18} aria-hidden="true" class="shrink-0" />
            <span class="text-sm">{t.message}</span>
            <button
                onclick={() => toast.remove(t.id)}
                aria-label="Dismiss notification"
                class="p-1 shrink-0 hover:opacity-70"
            >
                <X size={14} />
            </button>
        </div>
    {/each}
</div>
