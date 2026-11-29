import { ButtonHTMLAttributes } from 'react';
export interface ReactionButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    /** The emoji character to display. */
    emoji: string;
    /** Number of users who reacted with this emoji. */
    count: number;
    /** Whether the current user has reacted with this emoji. */
    byCurrentUser?: boolean;
    /** Accessible name. Default: `{emoji} {count} reaction(s)`. An explicit `aria-label` still wins. */
    formatLabel?: (emoji: string, count: number) => string;
}
/**
 * A single emoji reaction button — shows the emoji, count, and highlights when the current user
 * has reacted. Fires onClick when clicked; the host owns toggle logic.
 *
 * The count animates up or down when the `count` prop changes.
 */
export default function ReactionButton({ emoji, count, byCurrentUser, formatLabel, className, onClick, ...rest }: ReactionButtonProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=ReactionButton.d.ts.map