import { HTMLAttributes, ReactNode } from 'react';
export interface CardButtonGroupProps extends HTMLAttributes<HTMLDivElement> {
    children: ReactNode;
    className?: string;
}
/**
 * Lays out Card Buttons in a horizontal row (Figma Card Button Group).
 * Defaults to `role="radiogroup"` — set child cards to `role="radio"`.
 * When children use `role="radio"`, applies the ARIA radio keyboard model
 * (roving tabindex + arrow selection with wrapping).
 */
export default function CardButtonGroup({ children, className, role, onKeyDown, onFocus, ...rest }: CardButtonGroupProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=CardButtonGroup.d.ts.map