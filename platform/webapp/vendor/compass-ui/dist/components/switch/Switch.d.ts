import { InputHTMLAttributes } from 'react';
export type SwitchSize = 'small' | 'medium' | 'large';
export interface SwitchProps extends Omit<InputHTMLAttributes<HTMLInputElement>, 'size' | 'type'> {
    /** Optional CSS class name. */
    className?: string;
    /** Size variant. Figma: Small (16px), Medium (20px), Large (24px). Default: Medium. */
    size?: SwitchSize;
    /** Primary label content. Rendered to the left of the switch. */
    children?: React.ReactNode;
    /** Optional secondary label (e.g. description) below the primary label. */
    secondaryLabel?: React.ReactNode;
    /** When true, primary label uses semi-bold (600) weight. Default: false. */
    semiBold?: boolean;
}
/**
 * A Switch is a real-world toggle: flip it, and the change happens. Use it for binary
 * settings that take effect immediately and don't need a separate "Save" step.
 */
declare const Switch: import('react').ForwardRefExoticComponent<SwitchProps & import('react').RefAttributes<HTMLInputElement>>;
export default Switch;
//# sourceMappingURL=Switch.d.ts.map