import { MouseEvent, ReactNode } from 'react';
export type ChannelSidebarItemLeadingVisual = 'public' | 'private' | 'group-message' | 'direct-message' | 'drafts' | 'insights' | 'threads' | 'dial-pad';
export type ChannelSidebarItemStatus = 'read' | 'unread' | 'mention';
export interface ChannelSidebarItemProps {
    className?: string;
    /** Channel or user display name. Accepts translated nodes. */
    name: ReactNode;
    /**
     * Text-only row (e.g. System Console navigation): no channel glyph or
     * overflow menu; name aligns with channel sidebar label padding.
     */
    hideLeadingVisual?: boolean;
    /** Leading visual type. Default: Public. Ignored when `hideLeadingVisual`. */
    leadingVisual?: ChannelSidebarItemLeadingVisual;
    /** Read/unread/mention state. Default: Read. */
    status?: ChannelSidebarItemStatus;
    /** Highlighted as the currently active item. */
    active?: boolean;
    /** Muted channel — reduces visual prominence. */
    muted?: boolean;
    /** Shows a call-in-progress indicator on the right. */
    callActive?: boolean;
    /** Shows the shared-channel icon after the name. */
    sharedChannel?: boolean;
    /** Mention count shown in the badge when status='mention'. */
    mentionCount?: number;
    /** Member count shown in the group icon when leadingVisual='group-message'. */
    memberCount?: number;
    /** Avatar image URL for leadingVisual='direct-message'. */
    avatarSrc?: string;
    /** Avatar alt text for leadingVisual='direct-message'. */
    avatarAlt?: string;
    /** Shows status badge on the avatar when leadingVisual='direct-message'. */
    showAvatarStatus?: boolean;
    /** Custom status emoji shown after the name for leadingVisual='direct-message'. */
    customStatusEmoji?: string;
    onClick?: () => void;
    /** Overflow menu (kebab). Sibling of the channel control so it is keyboard-reachable. */
    onMenuClick?: (event: MouseEvent<HTMLButtonElement>) => void;
    /** Visually hidden mention hint. Default: `{count} mention(s)`. */
    formatMentionLabel?: (count: number) => ReactNode;
    /** Visually hidden unread hint. Default: "unread". */
    unreadLabel?: ReactNode;
    /** Accessible name for the overflow menu button. Default: "Channel options". */
    menuLabel?: string;
}
/**
 * The Channel Sidebar Item is the row people use to move between channels, DMs, and group
 * messages. It compresses a lot of state — channel type, unread, mention count, mute,
 * in-call — into a single, scannable line.
 */
export default function ChannelSidebarItem({ className, name, hideLeadingVisual, leadingVisual, status, active, muted, callActive, sharedChannel, mentionCount, memberCount, avatarSrc, showAvatarStatus, customStatusEmoji, onClick, onMenuClick, formatMentionLabel, unreadLabel, menuLabel, }: ChannelSidebarItemProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=ChannelSidebarItem.d.ts.map