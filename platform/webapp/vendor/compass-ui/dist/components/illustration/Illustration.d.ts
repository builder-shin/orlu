import { ReactNode } from 'react';
export interface IllustrationProps {
    /** SVG component from `@orlu/compass-ui/illustrations/<name>`. */
    children: ReactNode;
    /** Optional CSS class name. */
    className?: string;
    /** Optional inline width (e.g. "100%", "320px"). */
    width?: string;
    /** Optional inline height. */
    height?: string;
    /** Accessible label; set to empty string for decorative only. */
    'aria-label'?: string;
}
/**
 * Illustration is the wrapper for brand SVG artwork shipped from
 * `@orlu/compass-ui/illustrations/<name>`. It enforces a consistent size box, contains
 * the SVG, and exposes an accessible label so screen readers can describe the artwork (or
 * skip it when it's purely decorative).
 */
export default function Illustration({ children, className, width, height, 'aria-label': ariaLabel, }: IllustrationProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=Illustration.d.ts.map