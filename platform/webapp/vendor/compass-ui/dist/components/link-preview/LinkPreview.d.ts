import { ReactNode } from 'react';
import { ImagePreviewProps } from '../image-preview/ImagePreview';
export type LinkPreviewImageSize = 'none' | 'small' | 'large';
export interface LinkPreviewProps {
    /** The site/domain label shown above the title. */
    siteName?: ReactNode;
    /** The main link title. Accepts translated nodes. */
    title?: ReactNode;
    /** Description text. Accepts translated nodes. */
    description?: ReactNode;
    /** Preview image URL. Pair with `imageSize` to choose layout. */
    imageSrc?: string;
    /** Alt text for the preview image. */
    imageAlt?: string;
    /** Small: square thumbnail on the right. Large: ImagePreview below text. */
    imageSize?: LinkPreviewImageSize;
    /** Whether the large image preview is collapsed. Only applies when `imageSize` is `large`. */
    imageCollapsed?: boolean;
    /** Callback when the large image collapse toggle is clicked. */
    onToggleImageCollapse?: () => void;
    /** Callback when copy-link is clicked on the large image preview. */
    onCopyImageLink?: () => void;
    /** Callback when download is clicked on the large image preview. */
    onDownloadImage?: () => void;
    /** Called when the dismiss control is clicked. Shown on hover when provided. */
    onDismiss?: () => void;
    /** Accessible name for the dismiss button. Default: "Remove link preview". */
    dismissLabel?: string;
    /** Label overrides for the large image preview. */
    imagePreviewLabels?: Pick<ImagePreviewProps, 'showLabel' | 'showAriaLabel' | 'collapseLabel' | 'copyLinkLabel' | 'downloadLabel'>;
    /** Optional CSS class name. */
    className?: string;
}
/**
 * Link Previews appear under a message whenever it contains a URL with rich metadata — a
 * documentation page, a blog post, a product link. They give the recipient enough context to
 * decide whether to click without forcing them to open the link cold.
 */
export default function LinkPreview({ siteName, title, description, imageSrc, imageAlt, imageSize, imageCollapsed, onToggleImageCollapse, onCopyImageLink, onDownloadImage, onDismiss, dismissLabel, imagePreviewLabels, className, }: LinkPreviewProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=LinkPreview.d.ts.map