<script lang="ts">
    import Play from "@lucide/svelte/icons/play";

    let { label, disabled = false, onclick }: { label: string; disabled?: boolean; onclick: () => void } =
        $props();
</script>

<button
    {onclick}
    {disabled}
    aria-label={label}
    title={label}
    class="w-14 h-14 bg-emerald-500 rounded-full flex items-center justify-center hover:scale-105 shadow-lg disabled:opacity-50 disabled:hover:scale-100"
>
    <Play size={24} fill="currentColor" class="text-black ml-1" />
</button>
