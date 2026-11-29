import { HTMLAttributes, ReactNode } from 'react';
import { UserAvatarGroupItem } from '../user-avatar-group/UserAvatarGroup';
export type ThreadFooterBadge = 'none' | 'unread' | 'mention';
export interface ThreadFooterProps extends HTMLAttributes<HTMLDivElement> {
    /** Reply count. Default: 3. */
    replyCount?: number;
    /** Participant avatars. Rendered with User Avatar Group (first 3 shown, overflow as +N). */
    avatars?: UserAvatarGroupItem[];
    /** Badge variant. Default: None. */
    badge?: ThreadFooterBadge;
    /** Shown when `badge` is Mention. Default: 1. */
    mentionCount?: number;
    /** Whether the current user is following the thread. Default: false. */
    following?: boolean;
    /** Last reply timestamp label. Shown on row hover when following. */
    lastReplyTime?: ReactNode;
    /** Called when Reply is clicked. */
    onReply?: () => void;
    /** Called when Follow/Following is clicked. */
    onFollowToggle?: () => void;
    /** Hover / active state for button highlight. Default: false. */
    hovered?: boolean;
    /** Optional CSS class name. */
    className?: string;
    /** Visible reply count. Default: `{count} reply` / `{count} replies`. */
    formatReplyCount?: (count: number) => ReactNode;
    /** Accessible name for the reply button. Default: `{count} reply` / `{count} replies`. */
    formatReplyLabel?: (count: number) => string;
    /** Visually hidden mention hint. Default: `{count} mention(s)`. */
    formatMentionLabel?: (count: number) => ReactNode;
    /** Visually hidden unread hint. Default: "Unread replies". */
    unreadLabel?: ReactNode;
    /** Visible follow button text when not following. Default: "Follow". */
    followLabel?: ReactNode;
    /** Visible follow button text when following. Default: "Following". */
    followingLabel?: ReactNode;
    /** Accessible name for the follow button when not following. Default: "Follow thread". */
    followAriaLabel?: string;
    /** Accessible name for the follow button when following. Default: "Unfollow thread". */
    unfollowAriaLabel?: string;
}
/**
 * The Thread Footer is the reply summary bar at the bottom of a message. It shows
 * participants, reply count, follow state, and last-reply time — the information someone
 * needs to decide whether to dive in.
 */
export default function ThreadFooter({ replyCount, avatars, badge, mentionCount, following, lastReplyTime, onReply, onFollowToggle, hovered, className, formatReplyCount, formatReplyLabel, formatMentionLabel, unreadLabel, followLabel, followingLabel, followAriaLabel, unfollowAriaLabel, ...rest }: ThreadFooterProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=ThreadFooter.d.ts.map