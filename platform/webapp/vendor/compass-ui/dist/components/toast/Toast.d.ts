import { HTMLAttributes, ReactNode } from 'react';
import { BuiltInButtonProps } from '../../utils/props';
export type ToastType = 'general' | 'info' | 'success' | 'warning' | 'danger';
export interface ToastProps extends HTMLAttributes<HTMLDivElement> {
    className?: string;
    /** Toast message. Accepts translated nodes (e.g. `<FormattedMessage/>`). */
    message: ReactNode;
    type?: ToastType;
    /** Optional icon override — pass `<Icon glyph={<SomeIcon />} />`; replaces the default type icon. Toast provides the correct size via context. */
    icon?: ReactNode;
    actionLabel?: ReactNode;
    onAction?: () => void;
    onDismiss?: () => void;
    /** Accessible name for the dismiss button. Default: "Dismiss". */
    dismissLabel?: string;
    /** Extra attributes for the dismiss button (e.g. `data-testid`). */
    dismissButtonProps?: BuiltInButtonProps;
}
/**
 * Toasts notify the user that an action has completed or surface a brief message about a
 * system process. They sit on top of the workflow without interrupting it, don't require
 * user input to disappear, and auto-dismiss after a short duration.
 */
export default function Toast({ className, message, type, icon, actionLabel, onAction, onDismiss, dismissLabel, dismissButtonProps, ...rest }: ToastProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=Toast.d.ts.map