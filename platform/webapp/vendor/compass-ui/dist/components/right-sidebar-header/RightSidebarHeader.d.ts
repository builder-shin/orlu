import { ReactNode } from 'react';
import { TagType } from '../tag/Tag';
export interface RightSidebarHeaderProps {
    /** Primary title text. Accepts translated nodes (e.g. `<FormattedMessage/>`). */
    title: ReactNode;
    /** Secondary title shown to the right of a vertical divider (e.g. parent channel name). */
    secondaryTitle?: ReactNode;
    /** Optional tag rendered next to the title (e.g. "BETA"). */
    tag?: ReactNode;
    /** Tag visual style. Default: Info. */
    tagType?: TagType;
    /** Optional leading element shown before the title — typically a `UserAvatar` or an icon. When passing an icon, use `<Icon glyph={<SomeIcon />} size="20" />` to align with the title text. */
    leadingIcon?: ReactNode;
    /** When set, shows a back button and calls this on click. */
    onBack?: () => void;
    /** Accessible name for the back button. Default: "Back". */
    backLabel?: string;
    /** When set, shows an expand/collapse button and calls this on click. */
    onExpand?: () => void;
    /** When true, the expand button shows the collapse icon. Requires `onExpand`. */
    expanded?: boolean;
    /** Accessible name for the expand button while collapsed. Default: "Expand". */
    expandLabel?: string;
    /** Accessible name for the expand button while expanded. Default: "Collapse". */
    collapseLabel?: string;
    /** When set, shows a pop out button (open in a new window) between expand and close, and calls this on click. */
    onPopout?: () => void;
    /** Accessible name for the pop out button. Default: "Open in new window". */
    popoutLabel?: string;
    /** When set, shows a close button and calls this on click. */
    onClose?: () => void;
    /** Accessible name for the close button. Default: "Close". */
    closeLabel?: string;
    /** Optional inline action label (e.g. "Follow"). Accepts translated nodes. */
    actionLabel?: ReactNode;
    /** Click handler for the action label. */
    onActionClick?: () => void;
    /** When true, the action button shows in its active state. */
    actionActive?: boolean;
    className?: string;
}
export default function RightSidebarHeader({ title, secondaryTitle, tag, tagType, leadingIcon, onBack, backLabel, onExpand, expanded, expandLabel, collapseLabel, onPopout, popoutLabel, onClose, closeLabel, actionLabel, onActionClick, actionActive, className, }: RightSidebarHeaderProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=RightSidebarHeader.d.ts.map