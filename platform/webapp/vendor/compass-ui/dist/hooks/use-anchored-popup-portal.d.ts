import { CSSProperties, ReactNode, RefObject } from 'react';
import { PopupPlacement } from '../utils/anchoredPopupPlacement';
export interface UseAnchoredPopupPortalOptions {
    /** Height used for the flip decision when content isn’t measured yet. */
    preferredHeight: number;
    /** Cap for scrollable menus (Select/Combobox). Omit for intrinsic panels. */
    maxHeightCap?: number;
    /** Ref to the portaled panel for measuring intrinsic height (DateRangePicker). */
    contentRef?: RefObject<HTMLElement | null>;
    /**
     * Portal mount node; defaults to `document.body` with viewport-fixed coords.
     * Custom containers must establish a positioning context (`position` other
     * than `static`); coords are converted to that container’s space.
     */
    portalContainer?: HTMLElement | null;
    zIndex?: number;
    /**
     * When true (default), fixed width matches the trigger.
     * DateRangePicker sets false and keeps its CSS width.
     */
    matchWidth?: boolean;
    gap?: number;
}
export interface UseAnchoredPopupPortalResult {
    placement: PopupPlacement;
    maxHeight: number;
    style: CSSProperties;
    /** Ref for the portaled surface — pass to `useOutsideClose` as a second root. */
    portalRef: RefObject<HTMLDivElement | null>;
    /** Wraps children in a portal to `portalContainer` or `document.body`. */
    renderPortal: (children: ReactNode) => ReactNode;
}
/**
 * Positions a form-widget popup in a portal with viewport-aware above/below flip.
 * Internal to compass-ui form widgets — not a general overlay positioning API.
 */
export declare function useAnchoredPopupPortal(anchorRef: RefObject<HTMLElement | null>, isOpen: boolean, options: UseAnchoredPopupPortalOptions): UseAnchoredPopupPortalResult;
//# sourceMappingURL=use-anchored-popup-portal.d.ts.map