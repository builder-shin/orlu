import { HTMLAttributes, ReactNode } from 'react';
import { BuiltInButtonProps } from '../../utils/props';
export type PopoverNoticeVariant = 'info' | 'success' | 'warning' | 'danger';
export interface PopoverNoticeAction {
    /** Button label. Accepts translated nodes (e.g. `<FormattedMessage/>`). */
    label: ReactNode;
    onClick?: () => void;
    emphasis?: 'primary' | 'tertiary';
    disabled?: boolean;
    /** Shows a spinner in the button and disables it. */
    loading?: boolean;
}
export interface PopoverNoticeProps extends Omit<HTMLAttributes<HTMLDivElement>, 'title' | 'children'> {
    /** Popover title. Accepts translated nodes (e.g. `<FormattedMessage/>`). */
    title: ReactNode;
    /** Body content. */
    children: ReactNode;
    /**
     * Semantic variant — sets the icon and its color automatically.
     * Ignored if `icon` is also provided.
     */
    variant?: PopoverNoticeVariant;
    /** Optional icon shown to the left of the title. Overrides the variant icon. Pass `<Icon glyph={<SomeIcon />} />` — PopoverNotice provides the correct size via context. */
    icon?: ReactNode;
    /** Action buttons rendered below the body. */
    actions?: PopoverNoticeAction[];
    /** When true, shows a "Don't show this again" checkbox. */
    showCheckbox?: boolean;
    /** Checkbox label override. Accepts translated nodes. Default: "Don't show this confirmation again". */
    checkboxLabel?: ReactNode;
    /** Callback when close button is clicked. */
    onClose?: () => void;
    /** Accessible name for the close button. Default: "Close". */
    closeLabel?: string;
    /** Extra attributes for the close button (e.g. `data-testid`). */
    closeButtonProps?: BuiltInButtonProps;
    /** Optional CSS class name. */
    className?: string;
}
/**
 * Popover Notice is a small overlay card that surfaces a transient message — a tip, a
 * confirmation, a warning — without taking over the screen. Think of it as a [Section
 * Notice](/components/section-notice) that floats: shorter, dismissable, and gone in five
 * seconds unless the user engages.
 */
export default function PopoverNotice({ title, children, variant, icon, actions, showCheckbox, checkboxLabel, onClose, closeLabel, closeButtonProps, className, ...rest }: PopoverNoticeProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=PopoverNotice.d.ts.map