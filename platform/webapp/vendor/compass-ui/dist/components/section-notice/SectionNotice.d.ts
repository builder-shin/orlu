import { HTMLAttributes, ReactNode } from 'react';
import { BuiltInButtonProps } from '../../utils/props';
export type SectionNoticeType = 'info' | 'warning' | 'danger' | 'success' | 'hint';
export interface SectionNoticeProps extends Omit<HTMLAttributes<HTMLDivElement>, 'title'> {
    /** Optional CSS class name. */
    className?: string;
    /** Type controls color-coding. Default: Info. */
    type?: SectionNoticeType;
    /** Optional leading icon. When omitted a default type icon is shown. Pass `<Icon glyph={<SomeIcon />} />` — SectionNotice provides the correct size via context. */
    icon?: ReactNode;
    /** Title / headline. Accepts translated nodes (e.g. `<FormattedMessage/>`). */
    title: ReactNode;
    /** Optional body description. */
    description?: ReactNode;
    /** Primary action button label. */
    primaryButtonLabel?: ReactNode;
    /** Primary action callback. */
    onPrimaryAction?: () => void;
    /** Disables the primary action button. */
    primaryActionDisabled?: boolean;
    /** Shows a spinner in the primary action button and disables it. */
    primaryActionLoading?: boolean;
    /** Secondary action button label. */
    secondaryButtonLabel?: ReactNode;
    /** Secondary action callback. */
    onSecondaryAction?: () => void;
    /** Disables the secondary action button. */
    secondaryActionDisabled?: boolean;
    /** Shows a spinner in the secondary action button and disables it. */
    secondaryActionLoading?: boolean;
    /** Called when dismiss (×) button is clicked. When omitted, dismiss button is hidden. */
    onDismiss?: () => void;
    /** Accessible name for the dismiss button. Default: "Dismiss". */
    dismissLabel?: string;
    /** Extra attributes for the dismiss button (e.g. `data-testid`). */
    dismissButtonProps?: BuiltInButtonProps;
}
/**
 * A Section Notice is an in-context alert that lives inside a settings page, admin panel, or
 * other content region. Use it to flag important information, report a state change, or
 * surface a problem the user needs to act on — without yanking them out of the flow.
 */
export default function SectionNotice({ className, type, icon, title, description, primaryButtonLabel, onPrimaryAction, secondaryButtonLabel, onSecondaryAction, primaryActionDisabled, primaryActionLoading, secondaryActionDisabled, secondaryActionLoading, onDismiss, dismissLabel, dismissButtonProps, ...rest }: SectionNoticeProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=SectionNotice.d.ts.map