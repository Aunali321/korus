import { tick } from 'svelte';
import type { Attachment } from 'svelte/attachments';

const FOCUSABLE = 'a[href], button:not([disabled]), input:not([disabled]), select, textarea, [tabindex]:not([tabindex="-1"])';

// modal makes an element behave as a modal dialog while attached: focus moves
// into it, Tab cycles inside it, Escape closes it, and focus returns to where
// it was once it closes.
export function modal(onclose: () => void): Attachment<HTMLElement> {
    return (node) => {
        const opener = document.activeElement instanceof HTMLElement ? document.activeElement : null;
        const focusable = () =>
            [...node.querySelectorAll<HTMLElement>(FOCUSABLE)].filter((el) => el.getClientRects().length > 0);
        // The attachment can run before the element's own attributes update,
        // while a dialog that slides in is still hidden and cannot take focus.
        let attached = true;
        tick().then(() => {
            if (attached) (focusable()[0] ?? node).focus();
        });

        function onkeydown(e: KeyboardEvent) {
            if (e.key === 'Escape') {
                e.stopPropagation();
                onclose();
                return;
            }
            if (e.key !== 'Tab') return;
            const items = focusable();
            const first = items[0];
            const last = items[items.length - 1];
            if (!first) {
                e.preventDefault();
            } else if (e.shiftKey && document.activeElement === first) {
                e.preventDefault();
                last.focus();
            } else if (!e.shiftKey && document.activeElement === last) {
                e.preventDefault();
                first.focus();
            }
        }

        node.addEventListener('keydown', onkeydown);
        return () => {
            attached = false;
            node.removeEventListener('keydown', onkeydown);
            opener?.focus();
        };
    };
}
