import { HTMLAttributes, ReactNode } from 'react';
export interface ErrorMessageProps extends HTMLAttributes<HTMLDivElement> {
    /** Optional CSS class name. */
    className?: string;
    /** The error message. Accepts translated nodes (e.g. `<FormattedMessage/>`). */
    message: ReactNode;
}
/**
 * Error Message is the inline red error line that appears below a form input when validation
 * fails. It pairs an alert glyph with a short, human-readable explanation so the user can
 * fix the field and move on.
 */
export default function ErrorMessage({ className, message, ...rest }: ErrorMessageProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=ErrorMessage.d.ts.map