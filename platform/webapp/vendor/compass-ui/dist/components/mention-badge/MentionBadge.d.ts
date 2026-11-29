/** Figma Mention Badge location context — controls color scheme. */
export type MentionBadgeLocation = 'sidebar' | 'menu-item' | 'icon-button' | 'channel';
/** Figma Mention Badge size. */
export type MentionBadgeSize = 'small' | 'medium' | 'large';
export interface MentionBadgeProps {
    /** Optional CSS class name. */
    className?: string;
    /** Mention count. Displays as-is up to 99; shows "99+" above that. */
    count: number;
    /** Color context. Figma: Location. Default: Sidebar. */
    location?: MentionBadgeLocation;
    /** Size variant. Figma: Size. Default: Small. */
    size?: MentionBadgeSize;
    /** Accessible name. Default: `{count} mention(s)`. */
    formatLabel?: (count: number) => string;
}
/**
 * Mention Badges show a numerical count of pending mentions. They appear next to channel
 * names in the sidebar, on app-bar icons, inline in menu items, and on center-channel lists
 * such as thread rows — small, high-contrast pills that pull the eye without dominating the
 * row.
 */
export default function MentionBadge({ className, count, location, size, formatLabel, }: MentionBadgeProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=MentionBadge.d.ts.map