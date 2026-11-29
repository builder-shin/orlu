import { ReactNode } from 'react';
export interface AdminConsoleHeaderProps {
    /** Page heading (Heading 500). */
    title: ReactNode;
    /** When true, shows a back control with a divider from the title block. */
    showBack?: boolean;
    /** Accessible name for the back button. Default: "Go back". */
    ariaLabelBack?: string;
    onBackClick?: () => void;
    /** Optional plan or edition tag beside the title. */
    enterpriseBadge?: boolean;
    /** Default: "Enterprise". Accepts translated nodes. */
    enterpriseBadgeLabel?: ReactNode;
    /** Optional actions on the trailing edge of the title row. */
    trailing?: ReactNode;
    className?: string;
}
/**
 * The Admin Console header is the stripe above scrolling System Console content. It anchors
 * the active page title, optional edition signalling, navigation back into nested settings,
 * and sparse trailing utilities.
 */
export default function AdminConsoleHeader({ title, showBack, ariaLabelBack, onBackClick, enterpriseBadge, enterpriseBadgeLabel, trailing, className, }: AdminConsoleHeaderProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=AdminConsoleHeader.d.ts.map