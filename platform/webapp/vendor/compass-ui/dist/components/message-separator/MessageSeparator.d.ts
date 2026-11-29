import { HTMLAttributes, ReactNode } from 'react';
export type MessageSeparatorType = 'date' | 'new-messages' | 'reply-count';
export interface MessageSeparatorProps extends HTMLAttributes<HTMLDivElement> {
    /** Separator variant. Default: Date. */
    type?: MessageSeparatorType;
    /** Label text. Defaults: 'Today' / 'New messages' / '4 replies'. Accepts translated nodes. */
    label?: ReactNode;
    /** Show AI summarize button (New Messages type only). Default: false. */
    showAiSummary?: boolean;
    /** Called when Summarize button is clicked. */
    onSummarize?: () => void;
    /** Visible Summarize button text. Default: "Summarize". */
    summarizeLabel?: ReactNode;
    /** Accessible name for the Summarize button. Default: "Summarize new messages with AI". */
    summarizeAriaLabel?: string;
    /** Optional CSS class name. */
    className?: string;
}
/**
 * Message Separators sit between messages in the stream to group them — by day, by reply
 * count, or to mark the boundary between read and unread. They help readers orient
 * themselves when scrolling back through history or returning to a busy channel.
 */
export default function MessageSeparator({ type, label, showAiSummary, onSummarize, summarizeLabel, summarizeAriaLabel, className, ...rest }: MessageSeparatorProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=MessageSeparator.d.ts.map