/** Figma Status Badge size. */
export type StatusBadgeSize = 'xx-small' | 'x-small' | 'small' | 'medium' | 'large';
/** Figma Status Badge status variant. */
export type StatusBadgeStatus = 'online' | 'away' | 'do-not-disturb' | 'offline';
export interface StatusBadgeProps {
    /** Optional CSS class name. */
    className?: string;
    /** Size variant. Figma: Size. Default: X-Small. */
    size?: StatusBadgeSize;
    /** Status variant. Figma: Status. Default: Online. */
    status?: StatusBadgeStatus;
}
/**
 * A Status Badge tells you whether someone is reachable. It pairs with an avatar or username
 * so a glance is enough to know if a teammate is online, focused, away, or signed out.
 */
export default function StatusBadge({ className, size, status, }: StatusBadgeProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=StatusBadge.d.ts.map