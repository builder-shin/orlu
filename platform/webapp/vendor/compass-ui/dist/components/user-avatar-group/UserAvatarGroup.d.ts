import { ReactNode } from 'react';
export type UserAvatarGroupSize = '20' | '24' | '28' | '32' | '40' | '48' | '56' | '64' | '72';
export interface UserAvatarGroupItem {
    /** Unique key for the list item. */
    key: string;
    /** Image URL for the avatar. Omit to render the Fallback (initials) variant. */
    src?: string;
    /** Alt text / display name for the avatar. Drives initials and fallback colour. */
    name: string;
}
export interface UserAvatarGroupProps {
    /** Array of avatar items to display. */
    avatars: UserAvatarGroupItem[];
    /** Maximum number of avatars to show before showing the overflow count. Default: 3. */
    max?: number;
    /** Avatar size in px. Matches Figma Avatar Group size options. Default: '20'. */
    size?: UserAvatarGroupSize;
    /** Optional CSS class name. */
    className?: string;
    /** Accessible name for the group. Default: `{count} participants`. */
    formatGroupLabel?: (count: number) => string;
    /** Accessible name for the +N overflow. Default: `{count} more participants`. */
    formatOverflowLabel?: (count: number) => string;
    /** Overflow tooltip text. Default: up to three names, then `A, B, +N more`. */
    formatOverflowNames?: (hidden: UserAvatarGroupItem[]) => ReactNode;
}
/**
 * A User Avatar Group displays multiple participants as a stack of overlapping avatars. It's
 * a compact way to show "who's involved" — thread participants, channel members, call
 * attendees — without a list.
 */
export default function UserAvatarGroup({ avatars, className, max, size, formatGroupLabel, formatOverflowLabel, formatOverflowNames, }: UserAvatarGroupProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=UserAvatarGroup.d.ts.map