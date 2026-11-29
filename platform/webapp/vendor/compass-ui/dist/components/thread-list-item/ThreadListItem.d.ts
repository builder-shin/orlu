import { MouseEvent, ReactNode } from 'react';
import { UserAvatarGroupItem } from '../user-avatar-group/UserAvatarGroup';
export interface ThreadListItemProps {
    /** Whether this item is the active/selected thread. */
    active?: boolean;
    /** Badge in the left gutter. Default: None. Hidden when `active` is true. */
    badge?: 'none' | 'unread' | 'mention';
    /** Shown when `badge` is Mention. Default: 1. */
    mentionCount?: number;
    /** Author name. */
    authorName?: ReactNode;
    /** Channel/team label. */
    channelLabel?: ReactNode;
    /** Message preview text. */
    previewText?: ReactNode;
    /** Timestamp label. */
    timestamp?: ReactNode;
    /** Number of replies. */
    replyCount?: number;
    /** Stacked avatars for recent participants. Pass `[]` to hide. When omitted, uses demo participants. */
    participants?: UserAvatarGroupItem[];
    /** Optional thread title. */
    threadTitle?: ReactNode;
    /** Optional CSS class name. */
    className?: string;
    /** Opens the thread. Sibling of the overflow menu for keyboard reachability. */
    onClick?: () => void;
    /** Thread overflow menu handler. */
    onMenuClick?: (event: MouseEvent<HTMLButtonElement>) => void;
    /** Visible reply count. Default: `1 reply` / `{count} replies`. */
    formatReplyCount?: (count: number) => ReactNode;
    /** Visually hidden mention hint. Default: `{count} mention(s)`. */
    formatMentionLabel?: (count: number) => ReactNode;
    /** Visually hidden unread hint. Default: "unread". */
    unreadLabel?: ReactNode;
    /** Accessible name for the overflow menu button. Default: "Thread actions". */
    menuLabel?: string;
}
/**
 * The Thread List Item is a single entry in the Threads view. Each row gives the user enough
 * context — who, where, what, when — to decide whether to open the thread without opening
 * it.
 */
export default function ThreadListItem({ active, badge, mentionCount, authorName, channelLabel, previewText, timestamp, replyCount, participants: participantsProp, threadTitle, className, onClick, onMenuClick, formatReplyCount, formatMentionLabel, unreadLabel, menuLabel, }: ThreadListItemProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=ThreadListItem.d.ts.map