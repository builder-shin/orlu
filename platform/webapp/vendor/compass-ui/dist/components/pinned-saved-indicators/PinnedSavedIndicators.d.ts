import { ReactNode } from 'react';
export interface PinnedSavedIndicatorsProps {
    /** Optional CSS class on the root. */
    className?: string;
    /** Accessible name for the row. Default: "Pinned and Saved". */
    'aria-label'?: string;
    /** Default: "Pinned". */
    pinnedLabel?: ReactNode;
    /** Default: "Saved". */
    savedLabel?: ReactNode;
}
/**
 * Pinned + Saved row shown above a message when applicable (Patterns — Message).
 */
export default function PinnedSavedIndicators({ className, 'aria-label': ariaLabel, pinnedLabel, savedLabel, }: PinnedSavedIndicatorsProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=PinnedSavedIndicators.d.ts.map