import { ReactNode } from 'react';
export type TooltipArrow = 'top' | 'right' | 'bottom' | 'left';
export interface TooltipShortcutKey {
    label: string;
}
export interface TooltipProps {
    /** Tooltip label. Accepts translated nodes (e.g. `<FormattedMessage/>`). */
    label: ReactNode;
    /** Arrow direction. Default: Right. */
    arrow?: TooltipArrow;
    /** Optional hint text shown below label. */
    hint?: ReactNode;
    /** Optional keyboard shortcut keys shown below label. */
    shortcutKeys?: TooltipShortcutKey[];
    /** Optional leading icon — pass `<Icon glyph={<SomeIcon />} />`; Tooltip provides the correct size via context. */
    icon?: ReactNode;
    /** Optional CSS class name. */
    className?: string;
}
/**
 * Tooltips surface short, supporting text on hover. Reach for a tooltip when the affordance
 * behind it isn't fully self-explanatory — an Icon Button, a truncated label, a keyboard
 * shortcut. Don't reach for one when the label is already on screen.
 */
export default function Tooltip({ label, arrow, hint, shortcutKeys, icon, className, }: TooltipProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=Tooltip.d.ts.map