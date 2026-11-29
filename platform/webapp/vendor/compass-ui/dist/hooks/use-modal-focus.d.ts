import { RefObject } from 'react';
export interface UseModalFocusOptions {
    /** Element to focus on mount. Falls back to the dialog root. */
    initialFocusRef?: RefObject<HTMLElement | null>;
    /** Close on Escape. Default true. */
    closeOnEscape?: boolean;
    onClose?: () => void;
    /**
     * When false (e.g. during an exit transition) Tab and Escape are no longer
     * handled and the modal leaves the stack, but focus is still restored on
     * unmount. Default true.
     */
    active?: boolean;
}
/**
 * Dialog focus and keyboard behavior for a modal panel: initial focus, Tab trap
 * (focusable elements computed at keypress), Escape (skipped when already
 * handled), and focus restore on unmount.
 *
 * Tab and Escape are handled by one document listener, so the trap still holds
 * when focus sits outside the dialog (e.g. after a backdrop click), and only
 * the topmost active modal responds. Events whose default was prevented (by an
 * inner widget or the host's `onKeyDown`) are ignored.
 */
export declare function useModalFocus(rootRef: RefObject<HTMLElement | null>, { initialFocusRef, closeOnEscape, onClose, active, }: UseModalFocusOptions): void;
//# sourceMappingURL=use-modal-focus.d.ts.map