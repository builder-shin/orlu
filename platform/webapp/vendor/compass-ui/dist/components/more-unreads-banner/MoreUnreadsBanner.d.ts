import { ReactNode } from 'react';
export type MoreUnreadsBannerDirection = 'up' | 'down';
export type MoreUnreadsBannerSize = 'small' | 'medium' | 'large';
export interface MoreUnreadsBannerProps {
    /** Optional CSS class name. */
    className?: string;
    /** Arrow direction. Default: Up. */
    direction?: MoreUnreadsBannerDirection;
    /** Size variant. Default: Medium. */
    size?: MoreUnreadsBannerSize;
    /** Callback when the banner is clicked. */
    onClick?: () => void;
    /** Visible label. Default: "More unreads". */
    label?: ReactNode;
}
/**
 * The More Unreads Banner is the small pill that floats inside the channel sidebar to tell
 * the user there are unread channels above or below the current scroll position. One arrow,
 * one label — clicking it scrolls to the next unread.
 */
export default function MoreUnreadsBanner({ className, direction, size, onClick, label, }: MoreUnreadsBannerProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=MoreUnreadsBanner.d.ts.map