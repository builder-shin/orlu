import { InputHTMLAttributes } from 'react';
export type CheckboxSize = 'small' | 'medium' | 'large';
export interface CheckboxProps extends Omit<InputHTMLAttributes<HTMLInputElement>, 'size' | 'type'> {
    /** Optional CSS class name. */
    className?: string;
    /** When true, shows indeterminate (minus) state. Syncs to native input.indeterminate. */
    indeterminate?: boolean;
    /** Size variant. Figma: Small (12px), Medium (16px), Large (20px). Default: Medium. */
    size?: CheckboxSize;
    /** When true, uses error/destructive styling (red fill when checked). */
    invalid?: boolean;
    /** Label content. Rendered next to the checkbox. */
    children?: React.ReactNode;
}
/**
 * A Checkbox lets people pick any number of options from a set, or toggle a single setting
 * on or off. Each box represents one independent choice — pick none, some, or all.
 */
declare const Checkbox: import('react').ForwardRefExoticComponent<CheckboxProps & import('react').RefAttributes<HTMLInputElement>>;
export default Checkbox;
//# sourceMappingURL=Checkbox.d.ts.map