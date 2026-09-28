<script lang="ts">
    let { value, label, accent }: { value: string | number; label: string; accent: string } =
        $props();
</script>

<div class="bg-zinc-900 border border-zinc-800 rounded-xl p-4 md:p-6">
    <div class="text-2xl md:text-3xl font-bold {accent}">{value}</div>
    <div class="text-sm text-zinc-400 mt-1">{label}</div>
</div>
