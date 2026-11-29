import { HTMLAttributes, ReactNode } from 'react';
export interface ReactionItem {
    emoji: string;
    count: number;
    /** Whether the current user reacted with this emoji. */
    byCurrentUser?: boolean;
}
export interface ReactionsRowProps extends HTMLAttributes<HTMLDivElement> {
    /** List of reactions to display. */
    reactions?: ReactionItem[];
    /** Whether to show the add-reaction button. Default: false. */
    showAddReaction?: boolean;
    /** Whether to show the acknowledge button. */
    acknowledged?: boolean;
    /** Acknowledge count. */
    acknowledgeCount?: number;
    /** Whether the current user has acknowledged. Default: false. */
    currentUserAcknowledged?: boolean;
    /** Called when add-reaction is clicked. */
    onAddReaction?: () => void;
    /** Called when a Reaction Button is clicked. */
    onReactionClick?: (emoji: string) => void;
    /** Called when the acknowledge button is clicked. */
    onAcknowledge?: () => void;
    /** Visible acknowledge button text. Default: "Acknowledge". */
    acknowledgeLabel?: ReactNode;
    /** Accessible name for the acknowledge button. Default: "Acknowledge message". */
    acknowledgeAriaLabel?: string;
    /** Accessible name for the add-reaction button. Default: "Add reaction". */
    addReactionLabel?: string;
    /** Accessible name for each reaction button. Default: `{emoji} {count} reaction(s)`. */
    formatReactionLabel?: (emoji: string, count: number) => string;
    /** Optional CSS class name. */
    className?: string;
}
/**
 * Reactions Row is the strip of Reaction Buttons below a message — the lightest weight way to
 * respond, applaud, or acknowledge without adding to the thread. The component handles the
 * count, the "this is mine" highlight, and the add-reaction affordance.
 */
export default function ReactionsRow({ reactions, showAddReaction, acknowledged, acknowledgeCount, currentUserAcknowledged, onAddReaction, onReactionClick, onAcknowledge, acknowledgeLabel, acknowledgeAriaLabel, addReactionLabel, formatReactionLabel, className, ...rest }: ReactionsRowProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=ReactionsRow.d.ts.map