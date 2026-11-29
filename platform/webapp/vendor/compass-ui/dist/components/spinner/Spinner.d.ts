import { HTMLAttributes } from 'react';
export type SpinnerSize = '10' | '12' | '16' | '20' | '24' | '28' | '32';
export interface SpinnerProps extends Omit<HTMLAttributes<HTMLSpanElement>, 'role'> {
    size?: SpinnerSize;
    inverted?: boolean;
    /** Accessible name announced with `role="status"`. Default: "Loading". Pass a translated string to localize. */
    'aria-label'?: string;
}
/**
 * A Spinner is the all-purpose indicator that something is happening but the duration is
 * unknown. It signals "wait" without claiming to know how long the wait will be.
 */
export default function Spinner({ size, inverted, className, 'aria-label': ariaLabel, style, ...htmlProps }: SpinnerProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=Spinner.d.ts.map