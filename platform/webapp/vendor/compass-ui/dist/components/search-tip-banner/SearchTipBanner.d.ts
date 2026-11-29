import { ReactNode } from 'react';
export interface ShortcutKey {
    /** Key label (e.g. `⌘`, `Shift`). Kept as `string`: it doubles as the React key. */
    label: string;
}
export interface SearchTipBannerProps {
    /** Text shown before the shortcut keys. Default: "Tip: Try". Accepts translated nodes. */
    prefix?: ReactNode;
    /** Text shown after the shortcut keys. Default: "to search this channel". Accepts translated nodes. */
    suffix?: ReactNode;
    /** Keyboard shortcut keys to display. */
    shortcutKeys?: ShortcutKey[];
    /** Called when the dismiss button is clicked. */
    onDismiss?: () => void;
    /** Accessible name for the dismiss button. Default: "Dismiss tip". */
    dismissLabel?: string;
    /** Optional CSS class name. */
    className?: string;
    /** Custom content to replace the default tip content. */
    children?: ReactNode;
}
/**
 * The Search Tip Banner nudges people toward the keyboard shortcut for in-channel search. It
 * appears once a user has scrolled up far enough that they're clearly looking for something,
 * and offers a faster path than scroll-and-skim.
 */
export default function SearchTipBanner({ prefix, suffix, shortcutKeys, onDismiss, dismissLabel, className, children, }: SearchTipBannerProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=SearchTipBanner.d.ts.map