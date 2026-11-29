import { default as React } from 'react';
export interface PermalinkPreviewProps {
    /** Sender's display name. Kept as `string`: it's also the avatar's alt text. */
    authorName?: string;
    /** Avatar image src. */
    avatarSrc: string;
    /** Timestamp label. */
    timestamp?: React.ReactNode;
    /** The quoted message body text. Ignored when `children` is provided. */
    messageText?: React.ReactNode;
    /**
     * Rich content to render in the message body instead of the plain `messageText` string.
     * Use this to embed structured content such as attachment cards or formatted fields.
     * When present, `messageText` is not rendered.
     */
    children?: React.ReactNode;
    /** "Originally posted in ~Channel" footer text. */
    originalChannel?: React.ReactNode;
    /**
     * Full footer line. Default: `Originally posted in {originalChannel}`.
     * Pass a translated node to localize the surrounding copy.
     */
    originalChannelLabel?: React.ReactNode;
    /** Called when the dismiss control is clicked. Shown on hover when provided. */
    onDismiss?: () => void;
    /** Accessible name for the dismiss button. Default: "Remove permalink preview". */
    dismissLabel?: string;
    /** Expand toggle text. Default: "Show more". */
    showMoreLabel?: React.ReactNode;
    /** Collapse toggle text. Default: "Show less". */
    showLessLabel?: React.ReactNode;
    /** Optional CSS class name. */
    className?: string;
}
/**
 * A Permalink Preview renders an inline card for a message that another message links to.
 * Sender, timestamp, body, and origin channel — enough context to recognise the quoted
 * message without leaving where you are.
 */
export default function PermalinkPreview({ authorName, avatarSrc, timestamp, messageText, children, originalChannel, originalChannelLabel, onDismiss, dismissLabel, showMoreLabel, showLessLabel, className, }: PermalinkPreviewProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=PermalinkPreview.d.ts.map