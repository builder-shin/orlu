import { HTMLAttributes } from 'react';
export type ProgressBarSize = 'small' | 'large';
export interface ProgressBarProps extends HTMLAttributes<HTMLDivElement> {
    /** Progress value 0–100. Default: 0. */
    value?: number;
    /** Size variant. Default: Large. */
    size?: ProgressBarSize;
    /**
     * When true, fill color shifts from green→yellow→red based on percentage.
     * When false, uses the default brand blue. Default: false.
     */
    semanticColors?: boolean;
    /**
     * When true, shows an animated bar for work with an unknown total and omits
     * `aria-valuenow`. `value` and `semanticColors` are ignored. Default: false.
     */
    indeterminate?: boolean;
    /** Accessible label for the progress bar. Default: "Progress". */
    'aria-label'?: string;
    /** Optional CSS class name. */
    className?: string;
}
/**
 * Progress Bar shows determinate progress through a wait state — an upload finishing, a
 * quota filling, an import running. Use it when the duration or total is known; reach for
 * [Spinner](/components/spinner) when it isn't.
 */
export default function ProgressBar({ value, size, semanticColors, indeterminate, 'aria-label': ariaLabel, className, ...rest }: ProgressBarProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=ProgressBar.d.ts.map