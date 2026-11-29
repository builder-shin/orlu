import { ReactNode } from 'react';
export type SelectSize = 'small' | 'medium' | 'large';
export type SelectOption = {
    value: string;
    /** Kept as `string` like `ComboboxOption.label` (which drives filtering), so option lists can be shared. */
    label: string;
    disabled?: boolean;
    leadingVisual?: ReactNode;
    /** Accepts translated nodes. */
    secondaryLabel?: ReactNode;
};
export interface SelectProps {
    options: SelectOption[];
    value?: string;
    defaultValue?: string;
    onChange?: (value: string) => void;
    /** Shown on the trigger when no value is selected. Empty-value options are not listed in the menu. */
    placeholder?: string;
    label?: ReactNode;
    /** Leading icon — pass `<Icon glyph={<SomeIcon />} />`; Select provides the correct size via context. */
    leadingIcon?: ReactNode;
    size?: SelectSize;
    invalid?: boolean;
    disabled?: boolean;
    id?: string;
    name?: string;
    className?: string;
    'aria-label'?: string;
    /**
     * Accessible name for the options list when `label` isn't a string and no
     * `aria-label` is set. Default: "Options".
     */
    listboxLabel?: string;
    /** Portal mount node for the menu; defaults to `document.body`. */
    portalContainer?: HTMLElement | null;
    /** Stacking order for the portaled menu. */
    zIndex?: number;
}
/**
 * { value: 'town-square', label: 'Town Square' }, { value: 'off-topic', label: 'Off-Topic'
 * }, { value: 'design', label: 'Design' }, ];
 */
declare const Select: import('react').ForwardRefExoticComponent<SelectProps & import('react').RefAttributes<HTMLButtonElement>>;
export default Select;
//# sourceMappingURL=Select.d.ts.map