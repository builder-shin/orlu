import { HTMLAttributes, ReactNode } from 'react';
export type MessageActionsType = 'center-channel' | 'rhs' | 'search-results';
export interface MessageActionsProps extends HTMLAttributes<HTMLDivElement> {
    /** Context variant. Default: Center Channel. */
    type?: MessageActionsType;
    /** Whether the hover toolbar is visible. Default: true. */
    visible?: boolean;
    /** Whether collapsed reply threads feature is on. Default: true. */
    collapsedReplyThreads?: boolean;
    /** Whether quick reactions are shown. Default: true. */
    quickReactions?: boolean;
    /** Optional CSS class name. */
    className?: string;
    /** Accessible name for the toolbar. Default: "Message actions". An explicit `aria-label` still wins. */
    toolbarLabel?: string;
    /** Default: "React with thumbs up". */
    reactThumbsUpLabel?: string;
    /** Default: "React with raised hands". */
    reactRaisedHandsLabel?: string;
    /** Default: "React with OK hand". */
    reactOkHandLabel?: string;
    /** Default: "Add reaction". */
    addReactionLabel?: string;
    /** Default: "More actions". */
    moreActionsLabel?: string;
    /** Default: "Save message". */
    saveLabel?: string;
    /** Default: "AI actions". */
    aiActionsLabel?: string;
    /** Default: "Plugin actions". */
    pluginActionsLabel?: string;
    /** Default: "Reply in thread". */
    replyLabel?: string;
    /** Visible Jump button text (search results). Default: "Jump". */
    jumpLabel?: ReactNode;
    /** Accessible name for the Jump button. Default: "Jump to message". */
    jumpAriaLabel?: string;
}
/**
 * Message Actions is the floating toolbar that appears on a message when you hover, tab, or
 * long-press it. It bundles the most common per-message actions — react, save, reply, more —
 * into a small, context-aware row that hovers above the post.
 */
export default function MessageActions({ type, visible, collapsedReplyThreads, quickReactions, className, toolbarLabel, reactThumbsUpLabel, reactRaisedHandsLabel, reactOkHandLabel, addReactionLabel, moreActionsLabel, saveLabel, aiActionsLabel, pluginActionsLabel, replyLabel, jumpLabel, jumpAriaLabel, ...rest }: MessageActionsProps): import("react/jsx-runtime").JSX.Element | null;
//# sourceMappingURL=MessageActions.d.ts.map