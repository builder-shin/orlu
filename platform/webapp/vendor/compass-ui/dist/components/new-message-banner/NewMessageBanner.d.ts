import { ReactNode } from 'react';
export type NewMessageBannerType = 'jump-to-unreads' | 'new-replies';
export interface NewMessageBannerProps {
    /** Optional CSS class name. */
    className?: string;
    /** Type controls the layout. Default: JumpToUnreads. */
    type?: NewMessageBannerType;
    /** Unread count label text (e.g. "21 new messages since Saturday"). Used in JumpToUnreads type. Accepts translated nodes. */
    countLabel?: ReactNode;
    /** Called when the banner itself is clicked. */
    onClick?: () => void;
    /** Called when the dismiss (×) button is clicked. */
    onDismiss?: () => void;
    /** Visible label for the JumpToUnreads type. Default: "Jump to unreads". */
    jumpLabel?: ReactNode;
    /**
     * Accessible name for the jump button. Default: `{jumpLabel}, {countLabel}`
     * when both are strings. Pass it when either is a translated node.
     */
    jumpAriaLabel?: string;
    /** Visible label for the NewReplies type. Default: "New replies". */
    newRepliesLabel?: ReactNode;
    /** Accessible name for the dismiss button. Default: "Dismiss". */
    dismissLabel?: string;
}
/**
 * The New Messages Banner alerts the user that there's fresh activity in the channel they're
 * reading. It floats over the message stream so they can jump to the unread region in one
 * click — or dismiss it if they'd rather keep scrolling.
 */
export default function NewMessageBanner({ className, type, countLabel, onClick, onDismiss, jumpLabel, jumpAriaLabel, newRepliesLabel, dismissLabel, }: NewMessageBannerProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=NewMessageBanner.d.ts.map