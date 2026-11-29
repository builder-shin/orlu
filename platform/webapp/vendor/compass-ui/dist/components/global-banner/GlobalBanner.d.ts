import { ReactNode } from 'react';
import { BuiltInButtonProps } from '../../utils/props';
export type GlobalBannerType = 'general' | 'warning' | 'danger' | 'info' | 'success';
export interface GlobalBannerProps {
    /** Optional CSS class name. */
    className?: string;
    /** The message text. Accepts translated nodes (e.g. `<FormattedMessage/>`). */
    message: ReactNode;
    /** Optional type for color-coding. Default: General. */
    type?: GlobalBannerType;
    /** Optional leading icon — pass `<Icon glyph={<SomeIcon />} />`; GlobalBanner provides the correct size via context. */
    leadingIcon?: ReactNode;
    /** Label for the optional action button. Accepts translated nodes. */
    actionLabel?: ReactNode;
    /** Callback when the action button is clicked. */
    onAction?: () => void;
    /** Called when dismiss button is clicked. When omitted, dismiss button is hidden. */
    onDismiss?: () => void;
    /** Accessible name for the dismiss button. Default: "Dismiss". */
    dismissLabel?: string;
    /** Extra attributes for the dismiss button (e.g. `data-testid`). */
    dismissButtonProps?: BuiltInButtonProps;
}
/**
 * Global Banners sit at the very top of the application and broadcast something every user
 * in the workspace needs to know — a maintenance window, an expiring licence, a connectivity
 * problem, an available update. They span the full width of the app and stay visible until
 * they're dismissed or the condition resolves.
 */
export default function GlobalBanner({ className, message, type, leadingIcon, actionLabel, onAction, onDismiss, dismissLabel, dismissButtonProps, }: GlobalBannerProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=GlobalBanner.d.ts.map