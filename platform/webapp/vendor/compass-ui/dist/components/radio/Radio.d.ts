import { InputHTMLAttributes } from 'react';
export type RadioSize = 'small' | 'medium' | 'large';
export interface RadioProps extends Omit<InputHTMLAttributes<HTMLInputElement>, 'size' | 'type'> {
    /** Optional CSS class name. */
    className?: string;
    /** Size variant. Figma: Small (12px), Medium (16px), Large (20px). Default: Medium. */
    size?: RadioSize;
    /** When true, uses error/destructive styling (red when checked). */
    invalid?: boolean;
    /** Label content. Rendered next to the radio. */
    children?: React.ReactNode;
}
/**
 * Radios let people pick exactly one option from a small, mutually exclusive set — a
 * workspace plan, a notification cadence, a default theme. Use a Radio when the choices are
 * few enough to show at once and the user benefits from seeing every option side-by-side.
 */
declare const Radio: import('react').ForwardRefExoticComponent<RadioProps & import('react').RefAttributes<HTMLInputElement>>;
export default Radio;
//# sourceMappingURL=Radio.d.ts.map