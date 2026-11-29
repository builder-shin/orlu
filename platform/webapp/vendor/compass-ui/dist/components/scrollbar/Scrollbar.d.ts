import { CSSProperties, HTMLAttributes, ReactNode } from 'react';
export interface ScrollbarProps extends Omit<HTMLAttributes<HTMLDivElement>, 'children' | 'color' | 'onScroll'> {
    /** Scrollable content. */
    children: ReactNode;
    /**
     * CSS variable name (including the leading `--`) for the thumb RGB triplet.
     * Use this to recolor the thumb in dark surfaces (e.g. `--sidebar-text-rgb`).
     * When omitted, the thumb uses `--center-channel-color-rgb`.
     */
    color?: string;
    /**
     * Disable auto-hide; the thumb is visible whenever content overflows.
     * Default: false (auto-hide).
     */
    alwaysVisible?: boolean;
    /** Class applied to the SimpleBar root. */
    className?: string;
    /** Inline style applied to the SimpleBar root. */
    style?: CSSProperties;
    /** Scroll handler attached to the inner scrollable element. */
    onScroll?: (e: Event) => void;
}
/**
 * Scrollbars let people move through content that exceeds the viewport while showing where
 * they are in the larger whole. Compass uses a single, minimal treatment — a transparent
 * track with a thin, translucent thumb — so the scrollbar reads as a position indicator
 * first and a control second.
 */
declare const Scrollbar: import('react').ForwardRefExoticComponent<ScrollbarProps & import('react').RefAttributes<HTMLDivElement>>;
export default Scrollbar;
//# sourceMappingURL=Scrollbar.d.ts.map