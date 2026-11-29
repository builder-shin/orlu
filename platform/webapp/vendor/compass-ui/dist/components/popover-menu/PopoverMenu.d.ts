import { HTMLAttributes, ReactNode } from 'react';
export interface PopoverMenuProps extends HTMLAttributes<HTMLDivElement> {
    /** Parent menus use Elevation 4; nested child menus use Elevation 5. */
    variant?: 'parent' | 'child';
    /**
     * Controlled visibility with the Compass popover transition (scale + fade in,
     * reverse on close); the menu unmounts after the exit. Omit to always render
     * without transition. The host owns the state and positioning.
     */
    open?: boolean;
    /** Called after the exit transition finishes and the menu unmounts (only when `open` is controlled). */
    onExited?: () => void;
    children: ReactNode;
}
/**
 * Surface container for popover-style menus — border, fill, elevation, and width
 * constraints per Compass. Compose with {@link MenuItem} rows and optional
 * titles, group labels, and dividers. Use {@link PopoverMenuScroll} when the item
 * list should scroll while a {@link PopoverMenuTitle} stays pinned.
 */
export default function PopoverMenu({ variant, open, onExited, children, className, ...rest }: PopoverMenuProps): import("react/jsx-runtime").JSX.Element | null;
export interface PopoverMenuScrollProps {
    children: ReactNode;
    /** Maximum height of the scrollable region (coerces numbers to px). */
    maxHeight: string | number;
    className?: string;
}
/** Scrollable region for long item lists; keeps a sibling title visible when used with `maxHeight`. */
export declare function PopoverMenuScroll({ maxHeight, children, className, }: PopoverMenuScrollProps): import("react/jsx-runtime").JSX.Element;
export interface PopoverMenuTitleProps extends HTMLAttributes<HTMLParagraphElement> {
    children: ReactNode;
}
/** Optional heading above menu items; keep pinned outside a scrolling body when using `maxHeight` on `PopoverMenu`. */
export declare function PopoverMenuTitle({ children, className, ...rest }: PopoverMenuTitleProps): import("react/jsx-runtime").JSX.Element;
export interface PopoverMenuGroupProps extends HTMLAttributes<HTMLDivElement> {
    children: ReactNode;
    /** Accessible label when the group has no visible `PopoverMenuGroupTitle`. */
    'aria-label'?: string;
}
/** Groups related menu items. */
export declare function PopoverMenuGroup({ children, className, ...rest }: PopoverMenuGroupProps): import("react/jsx-runtime").JSX.Element;
export interface PopoverMenuGroupTitleProps extends HTMLAttributes<HTMLParagraphElement> {
    children: ReactNode;
}
/** Optional label for a `PopoverMenuGroup`. */
export declare function PopoverMenuGroupTitle({ children, className, ...rest }: PopoverMenuGroupTitleProps): import("react/jsx-runtime").JSX.Element;
export type PopoverMenuDividerProps = HTMLAttributes<HTMLDivElement>;
/** Horizontal rule between groups or below a menu title. */
export declare function PopoverMenuDivider({ className, ...rest }: PopoverMenuDividerProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=PopoverMenu.d.ts.map