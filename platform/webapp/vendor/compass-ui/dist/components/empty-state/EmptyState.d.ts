import { HTMLAttributes, ReactNode } from 'react';
import { ButtonProps } from '../button/Button';
import { IllustrationProps } from '../illustration/Illustration';
export interface EmptyStateProps extends Omit<HTMLAttributes<HTMLDivElement>, 'title' | 'children' | 'onScroll'> {
    /** Illustration props (children = the SVG component). Rendered above the title. */
    illustration?: IllustrationProps;
    /** Main heading. Accepts translated nodes (e.g. `<FormattedMessage/>`). */
    title: ReactNode;
    /** Body description. Supports ReactNode for inline formatting. */
    description?: ReactNode;
    /** Button props (children = label). Rendered below the description. */
    action?: ButtonProps;
    /** Optional CSS class name. */
    className?: string;
}
/**
 * Empty State fills a view that has no content yet — no saved messages, no mentions, no
 * search results, no files. It pairs an illustration with a short explanation and, when
 * there's something the user can do next, a single action.
 */
export default function EmptyState({ illustration, title, description, action, className, ...rest }: EmptyStateProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=EmptyState.d.ts.map