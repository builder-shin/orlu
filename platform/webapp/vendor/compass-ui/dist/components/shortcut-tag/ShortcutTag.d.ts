export type ShortcutTagSize = 'small' | 'medium' | 'large';
export type ShortcutTagLocation = 'default' | 'tooltips';
export type ShortcutTagProps = {
    /** Key label (e.g. `⌘`, `Shift`, `K`). */
    label: string;
    size?: ShortcutTagSize;
    /** Default for menus and light surfaces; Tooltips for dark overlays. */
    location?: ShortcutTagLocation;
    className?: string;
};
/**
 * Keyboard shortcut key chip for menus, tooltips, and popovers.
 *
 * @see Figma Shortcut Tag (Source: xkm54Q9IQcyo3c0pGeNIMH)
 */
export default function ShortcutTag({ label, size, location, className, }: ShortcutTagProps): import("react/jsx-runtime").JSX.Element;
export type ShortcutTagGroupProps = {
    /** Individual key labels (e.g. `['Ctrl', 'K']`). */
    labels: string[];
    size?: ShortcutTagSize;
    location?: ShortcutTagLocation;
    className?: string;
};
/** Inline row of shortcut tags for prose and notice copy. */
export declare function ShortcutTagGroup({ labels, size, location, className, }: ShortcutTagGroupProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=ShortcutTag.d.ts.map