import { ButtonHTMLAttributes, ReactNode } from 'react';
export interface MenuItemProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    /** Primary label. Accepts translated nodes (e.g. `<FormattedMessage/>`). */
    label: ReactNode;
    /** Optional secondary label. */
    secondaryLabel?: ReactNode;
    /** Where the secondary label appears. Default: 'below'. */
    secondaryLabelPosition?: 'inline' | 'below';
    /** Custom content for the leading slot. When omitted, shows placeholder icon. When passing an icon, use `<Icon glyph={<SomeIcon />} />` — MenuItem provides the correct size via context. */
    leadingVisual?: ReactNode;
    /** Show the leading visual slot. Default: true. */
    leadingElement?: boolean;
    /** Custom content for the trailing slot. When omitted with trailingElement=true, shows check icon. When passing an icon, use `<Icon glyph={<SomeIcon />} />` — MenuItem provides the correct size via context. */
    trailingVisual?: ReactNode;
    /** Show the trailing visual slot. Default: false. */
    trailingElement?: boolean;
    /** Emoji character for custom status, shown inline after the label. */
    customStatusEmoji?: string;
    /** Show "NEW" label tag. */
    tag?: boolean;
    /** Text of the `tag`. Default: "NEW". */
    tagLabel?: ReactNode;
    /** Inline mention count badge. */
    mentionCount?: number;
    /** Destructive (danger) styling. */
    destructive?: boolean;
    /** Highlight row (e.g. submenu parent while child menu is open). */
    active?: boolean;
}
/**
 * Menu Items are the rows inside a Menu — the smallest selectable unit in any dropdown,
 * kebab, or context menu. One label, optional supporting visuals, and a clear hit target.
 */
declare const MenuItem: import('react').ForwardRefExoticComponent<MenuItemProps & import('react').RefAttributes<HTMLButtonElement>>;
export default MenuItem;
//# sourceMappingURL=MenuItem.d.ts.map