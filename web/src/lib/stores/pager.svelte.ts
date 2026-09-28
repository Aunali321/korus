import type { Page } from '$lib/types';

export type PageFetcher<T> = (offset: number, limit: number, signal: AbortSignal) => Promise<T[] | Page<T>>;

export type Pager<T> = ReturnType<typeof createPager<T>>;

/* Loads a server list one page at a time. `more` is safe to call repeatedly:
   it does nothing while a page is loading, after the last page, or after a
   failure until `retry`. */
export function createPager<T>(fetchPage: PageFetcher<T>, limit: number) {
    let items = $state.raw<T[]>([]);
    let total = $state<number | null>(null);
    let loading = $state(false);
    let failed = $state(false);
    let done = $state(false);
    let controller: AbortController | null = null;

    async function more() {
        if (loading || done || failed) return;
        loading = true;
        const current = (controller = new AbortController());
        try {
            const page = await fetchPage(items.length, limit, current.signal);
            const next = Array.isArray(page) ? page : page.items;
            if (!Array.isArray(page)) total = page.total;
            items = [...items, ...next];
            done = next.length < limit || (total !== null && items.length >= total);
        } catch (err) {
            if (current.signal.aborted) return;
            console.error('Failed to load page:', err);
            failed = true;
        } finally {
            if (controller === current) {
                controller = null;
                loading = false;
            }
        }
    }

    function retry() {
        failed = false;
        return more();
    }

    function abort() {
        controller?.abort();
        controller = null;
        loading = false;
    }

    // The edits below mirror a change the server already made, so the next
    // page's offset stays aligned with the server's list.
    function prepend(item: T) {
        items = [item, ...items];
        if (total !== null) total++;
    }

    function map(fn: (item: T) => T) {
        items = items.map(fn);
    }

    function remove(match: (item: T) => boolean) {
        const kept = items.filter((item) => !match(item));
        if (total !== null) total -= items.length - kept.length;
        items = kept;
    }

    return {
        get items() { return items; },
        get total() { return total; },
        get loading() { return loading; },
        get failed() { return failed; },
        get done() { return done; },
        more,
        retry,
        abort,
        prepend,
        map,
        remove,
    };
}
