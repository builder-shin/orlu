import { ReactNode } from 'react';
export type ProfilePopoverUser = 'others' | 'you';
export interface ProfilePopoverCustomStatus {
    emoji: string;
    text: ReactNode;
    /** Label suffix like "Until Tomorrow". */
    expiresLabel?: ReactNode;
}
export interface ProfilePopoverLocalTime {
    /** Local time, e.g. "10:42 PM". */
    time: ReactNode;
    /** Timezone abbreviation, e.g. "EST". */
    timezone: ReactNode;
    /** Hour difference relative to viewer, e.g. "3 hrs behind". */
    hourDifference?: ReactNode;
}
export interface ProfilePopoverPhone {
    number: string;
    /** Category label, e.g. "NIPR", "NIPR Conf Bridge", "SIPR Extension". */
    label?: string;
    /** Trunk / gateway identifier, e.g. "DSN", "DISN Gateway". */
    sipTrunk?: string;
    /** Per-row phone glyph; overrides the popover-level `phoneIcon` when set. */
    icon?: ReactNode;
    href?: string;
    /** When provided, the number click runs this handler instead of navigating. */
    onClick?: () => void;
}
export interface ProfilePopoverProps {
    /** Whose profile is shown. Default: 'others'. */
    user?: ProfilePopoverUser;
    /** Avatar image URL. */
    avatarSrc: string;
    /** Avatar alt text. */
    avatarAlt: string;
    /** Full name. */
    name: ReactNode;
    /** @handle. */
    username: ReactNode;
    /** Job title. */
    title?: ReactNode;
    /** Email address. */
    email?: string;
    /** Phone rows shown under the email. */
    phones?: ProfilePopoverPhone[];
    /** Caption above the name, e.g. "Last online 6 hrs ago". */
    lastOnline?: ReactNode;
    /** Role tag shown at the very top, e.g. "System Admin". (Named `jobRole` to avoid clashing with the ARIA `role` attribute in JSX.) */
    jobRole?: ReactNode;
    /** Local time block. */
    localTime?: ProfilePopoverLocalTime;
    /** Custom status. */
    customStatus?: ProfilePopoverCustomStatus;
    /** Shared member org name. */
    sharedOrg?: ReactNode;
    /** Shows a Staff row. */
    staff?: boolean;
    /** Shows a Core Committer row. */
    coreCommitter?: boolean;
    /** GitHub handle — shows the GitHub profile row. */
    githubHandle?: string;
    onClose?: () => void;
    onPrimaryAction?: () => void;
    /** Inserts an @mention for this user in the active channel message input. */
    onMention?: () => void;
    /** Opens the Add to Channel flow for this user. */
    onAddToChannel?: () => void;
    /** Used when `callButton` is not provided; starts a simple outbound call action. */
    onCall?: () => void;
    onSend?: () => void;
    /** Replaces the default Call icon button in the footer when provided. */
    callButton?: ReactNode;
    /** Replaces the default phone glyph shown next to the phone number. */
    phoneIcon?: ReactNode;
    /** Animation state. Set to 'closing' to play the exit animation — listen via onAnimationEnd to unmount. */
    state?: 'open' | 'closing';
    /** Fires when an animation on the popover root ends (entrance or exit). */
    onAnimationEnd?: (e: React.AnimationEvent<HTMLDivElement>) => void;
    className?: string;
    /** Accessible name for the close button. Default: "Close". */
    closeLabel?: string;
    /** Staff row text. Default: "Staff". */
    staffLabel?: ReactNode;
    /** Core Committer row text. Default: "Core Committer". */
    coreCommitterLabel?: ReactNode;
    /** Local time heading. Default: `Local time ({timezone})`. */
    formatLocalTimeLabel?: (timezone: ReactNode) => ReactNode;
    /** Custom status heading. Default: "Status", plus ` ({expiresLabel})` when set. */
    formatStatusLabel?: (expiresLabel: ReactNode | undefined) => ReactNode;
    /** Primary button text for `user="others"`. Default: "Message". */
    messageLabel?: ReactNode;
    /** Primary button text for `user="you"`. Default: "Edit profile". */
    editProfileLabel?: ReactNode;
    /** Default: "Send message". */
    sendMessageLabel?: string;
    /** Default: "Mention user". */
    mentionLabel?: string;
    /** Default: "Add to channel". */
    addToChannelLabel?: string;
    /** Default: "Call". */
    callLabel?: string;
}
export default function ProfilePopover({ user, avatarSrc, avatarAlt, name, username, title, email, phones, lastOnline, jobRole, localTime, customStatus, sharedOrg, staff, coreCommitter, githubHandle, onClose, onPrimaryAction, onMention, onAddToChannel, onCall, onSend, callButton, phoneIcon, state, onAnimationEnd, className, closeLabel, staffLabel, coreCommitterLabel, formatLocalTimeLabel, formatStatusLabel, messageLabel, editProfileLabel, sendMessageLabel, mentionLabel, addToChannelLabel, callLabel, }: ProfilePopoverProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=ProfilePopover.d.ts.map