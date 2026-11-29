import { ReactNode } from 'react';
export type AdminPanelFooterStatus = 'none' | 'warning' | 'error';
export interface AdminPanelFooterProps {
    /** Primary footer action label. Default: "Save". Accepts translated nodes. */
    saveLabel?: ReactNode;
    /** Default: "Cancel". Accepts translated nodes. */
    cancelLabel?: ReactNode;
    onSave?: () => void;
    onCancel?: () => void;
    /** When true, Save uses disabled styling until the sheet is actionable. */
    saveDisabled?: boolean;
    /** Optional validation summary beside the buttons. */
    status?: AdminPanelFooterStatus;
    /**
     * Override default copy when `warning` | `error`. Defaults: "There are
     * outstanding issues in the form above." / "There are errors in the form above."
     */
    statusMessage?: ReactNode;
    className?: string;
}
/**
 * Admin Panel Footer pins Save and Cancel to the bottom of System Console form layouts. It
 * mirrors channel composer discipline: one primary commit path, a safe escape hatch, and
 * optional validation status without stealing focus from the draft.
 */
export default function AdminPanelFooter({ saveLabel, cancelLabel, onSave, onCancel, saveDisabled, status, statusMessage, className, }: AdminPanelFooterProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=AdminPanelFooter.d.ts.map