import { ReactNode } from 'react';
export type AttachmentCardFileType = 'text' | 'word' | 'excel' | 'powerpoint' | 'pdf' | 'image-icon' | 'image-thumbnail' | 'video' | 'audio' | 'generic' | 'patch' | 'zip' | 'code';
export type AttachmentCardState = 'default' | 'uploading' | 'uploaded';
export interface AttachmentCardProps {
    className?: string;
    /** File name to display. Also used in the default open-button name. */
    fileName: string;
    /** File type + size string shown below the filename, e.g. "TXT 15KB". */
    fileMeta?: ReactNode;
    /** Controls the icon shown on the left. Default: "generic". */
    fileType?: AttachmentCardFileType;
    /** Card state. Default: "default" (browsing context). */
    state?: AttachmentCardState;
    /** Upload progress 0–100. Used when state="uploading". */
    progress?: number;
    /** Thumbnail image URL. Used when fileType="image-thumbnail". */
    thumbnailSrc?: string;
    /** Optional channel tag label shown below the filename, e.g. "UX Design". */
    channelTag?: ReactNode;
    /** Optional date/time stamp, e.g. "Sep 24 5:14 PM". */
    dateTimeStamp?: ReactNode;
    /** Called when the card is activated to open the file or its preview. */
    onOpen?: () => void;
    /** Called when the remove or cancel button is clicked. */
    onRemove?: () => void;
    /** Called when the download button is clicked (visible on hover in default state). */
    onDownload?: () => void;
    /** Called when the more-options button is clicked (visible on hover in default state). */
    onMore?: () => void;
    /** Uploading status text. Default: `Uploading… ({progress}%)`. */
    formatUploadingLabel?: (progress: number) => ReactNode;
    /** Accessible name for the open button. Default: `Open {fileName}`. */
    formatOpenLabel?: (fileName: string) => string;
    /** Accessible name for the cancel button while uploading. Default: "Cancel upload". */
    cancelUploadLabel?: string;
    /** Accessible name for the remove button once uploaded. Default: "Remove attachment". */
    removeLabel?: string;
    /** Accessible name for the more-options button. Default: "More options". */
    moreLabel?: string;
    /** Accessible name for the download button. Default: "Download". */
    downloadLabel?: string;
}
/**
 * Attachment Cards represent a file shared in a channel, message, or task. Each card shows
 * the file's identity at a glance — type, name, size — and hosts the actions a viewer can
 * take on it.
 */
export default function AttachmentCard({ className, fileName, fileMeta, fileType, state, progress, thumbnailSrc, channelTag, dateTimeStamp, onOpen, onRemove, onDownload, onMore, formatUploadingLabel, formatOpenLabel, cancelUploadLabel, removeLabel, moreLabel, downloadLabel, }: AttachmentCardProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=AttachmentCard.d.ts.map