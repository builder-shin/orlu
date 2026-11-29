import { ReactNode } from 'react';
export type ImagePreviewAspectRatio = '16:9' | '4:3' | '1:1';
export interface ImagePreviewProps {
    /** Image src URL. */
    src: string;
    /** Alt text. */
    alt?: string;
    /** Whether the preview is collapsed (shows toggle label only). */
    collapsed?: boolean;
    /** Callback when the collapse toggle is clicked. */
    onToggleCollapse?: () => void;
    /** Callback when the copy-link action is clicked. */
    onCopyLink?: () => void;
    /** Callback when the download action is clicked. */
    onDownload?: () => void;
    /** Aspect ratio of the image container. Default: 16:9 */
    aspectRatio?: ImagePreviewAspectRatio;
    /** Optional CSS class name. */
    className?: string;
    /** Visible text of the collapsed toggle. Default: "Show Image preview". */
    showLabel?: ReactNode;
    /** Accessible name of the collapsed toggle. Default: "Show image preview". */
    showAriaLabel?: string;
    /** Accessible name of the collapse button. Default: "Collapse image preview". */
    collapseLabel?: string;
    /** Accessible name of the copy-link button. Default: "Copy link". */
    copyLinkLabel?: string;
    /** Accessible name of the download button. Default: "Download". */
    downloadLabel?: string;
}
/**
 * Image Preview displays image attachments, markdown images, and inline image links inside
 * the message stream. It frames the image, shows hover actions for copy and download, and
 * lets the user collapse the preview when it's in the way. Keyboard activation
 * moves focus to the paired expand/collapse control; pointer activation does not.
 */
export default function ImagePreview({ src, alt, collapsed, onToggleCollapse, onCopyLink, onDownload, aspectRatio, className, showLabel, showAriaLabel, collapseLabel, copyLinkLabel, downloadLabel, }: ImagePreviewProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=ImagePreview.d.ts.map