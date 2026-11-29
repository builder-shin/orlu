export type PopupPlacement = 'above' | 'below';
export declare const ANCHORED_POPUP_GAP = 4;
export declare const ANCHORED_POPUP_VIEWPORT_MARGIN = 48;
export declare const ANCHORED_POPUP_MIN_HEIGHT = 120;
/** Default stacking above typical product chrome; hosts can override via zIndex. */
export declare const ANCHORED_POPUP_Z_INDEX = 1000;
export interface AnchoredPopupPlacementOptions {
    /** Gap between trigger and popup. Default: 4. */
    gap?: number;
    /** Reserved space at the viewport edge. Default: 48. */
    viewportMargin?: number;
    /** Height used to decide whether the popup fits below. */
    preferredHeight: number;
    /** Cap for scrollable menus (e.g. Select/Combobox 280). */
    maxHeightCap?: number;
    /** Floor so short viewports still show a scrollable list. Default: 120. */
    minHeight?: number;
}
export interface AnchoredPopupPlacementResult {
    placement: PopupPlacement;
    maxHeight: number;
}
/**
 * Prefers opening below the anchor; flips above when there isn’t enough room
 * below and there is more space above. Max-height is the available space in the
 * chosen direction, optionally capped.
 */
export declare function computeAnchoredPopupPlacement(anchorRect: Pick<DOMRect, 'top' | 'bottom'>, viewportHeight: number, options: AnchoredPopupPlacementOptions & {
    /** When set, flip/max-height use this box instead of the viewport. */
    bounds?: Pick<DOMRect, 'top' | 'bottom'>;
}): AnchoredPopupPlacementResult;
export interface AnchoredPopupFixedStyle {
    position: 'fixed' | 'absolute';
    top?: number;
    bottom?: number;
    left: number;
    width: number;
    zIndex: number;
}
export type AnchoredPopupBounds = Pick<DOMRect, 'top' | 'bottom' | 'left' | 'width' | 'height'>;
/** Mount element metrics for portaled absolute positioning. */
export interface AnchoredPopupContainerFrame {
    /** Visible viewport bounds used for flip/max-height. */
    bounds: Pick<DOMRect, 'top' | 'bottom'>;
    /** Maps a viewport anchor rect into mount padding-box coordinates. */
    anchorInContainer: (anchorRect: Pick<DOMRect, 'top' | 'bottom' | 'left' | 'width'>) => {
        left: number;
        top: number;
        bottom: number;
        width: number;
    };
    /** Visible padding-box height used for above `bottom` anchoring. */
    clientHeight: number;
    /** Current vertical scroll offset of the mount. */
    scrollTop: number;
}
export declare function getAnchoredPopupContainerFrame(mount: HTMLElement): AnchoredPopupContainerFrame;
/**
 * Fixed box coords for a portaled popup anchored to a trigger rect.
 * Below: top edge sits `gap` px under the trigger bottom.
 * Above: bottom edge sits `gap` px above the trigger top (uses `bottom` so
 * height does not affect the gap).
 *
 * When `containerFrame` is provided, returns `absolute` coords in the mount
 * padding box (accounts for scroll and client border offsets). Otherwise uses
 * viewport `fixed` coords (document.body default).
 */
export declare function computeAnchoredPopupFixedStyle(anchorRect: Pick<DOMRect, 'top' | 'bottom' | 'left' | 'width'>, placement: PopupPlacement, options: {
    gap?: number;
    zIndex?: number;
    /** Override width (defaults to trigger width). */
    width?: number;
    viewportHeight?: number;
    containerFrame?: AnchoredPopupContainerFrame;
}): AnchoredPopupFixedStyle;
//# sourceMappingURL=anchoredPopupPlacement.d.ts.map