import { ButtonHTMLAttributes, ReactNode } from 'react';
export type DropdownSize = 'x-small' | 'small' | 'medium' | 'large' | 'x-large';
export type DropdownAppearance = 'default' | 'inverted';
export type DropdownPadding = 'tight' | 'compact';
export interface DropdownProps extends Omit<ButtonHTMLAttributes<HTMLButtonElement>, 'size'> {
    /** Optional CSS class name. */
    className?: string;
    /** Label text shown in the trigger. */
    children: ReactNode;
    /** Optional leading icon — pass `<Icon glyph={<SomeIcon />} />`; Dropdown provides the correct size via context. */
    leadingIcon?: ReactNode;
    /** Trigger inset. Tight is default; Compact adds more padding (Figma). Default: Tight. */
    padding?: DropdownPadding;
    /** Size variant. Default: Medium. */
    size?: DropdownSize;
    /** Light or dark background context. Default: Default. */
    appearance?: DropdownAppearance;
    /** When true, the dropdown is in an open/active state. */
    isOpen?: boolean;
}
/**
 * A Dropdown is a heading-weight trigger that opens a Popover Menu. It reads as a title —
 * semibold, with a chevron — and signals "this label is also a control."
 */
export default function Dropdown({ className, children, leadingIcon, padding, size, appearance, isOpen, disabled, type, ...rest }: DropdownProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=Dropdown.d.ts.map