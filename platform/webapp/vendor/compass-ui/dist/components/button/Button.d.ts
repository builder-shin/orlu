import { ButtonHTMLAttributes, HTMLAttributes, ReactElement, ReactNode, RefAttributes } from 'react';
export type ButtonEmphasis = 'primary' | 'secondary' | 'tertiary' | 'quaternary' | 'link';
export type ButtonSize = 'x-small' | 'small' | 'medium' | 'large';
export type ButtonAppearance = 'default' | 'inverted';
interface ButtonOwnProps {
    /** default | inverted (for use on dark backgrounds). Maps to Figma "Style". */
    appearance?: ButtonAppearance;
    /** Optional CSS class name. */
    className?: string;
    /** When true, uses destructive (danger) styling. */
    destructive?: boolean;
    /** Visual emphasis. Default: primary. */
    emphasis?: ButtonEmphasis;
    /** Leading icon — pass `<Icon glyph={<YourIcon />} />`. Button provides the correct size via context; no `size` prop needed on the Icon. */
    leadingIcon?: ReactNode;
    /** When true, shows a Spinner in the leading slot and disables the button (or blocks navigation when `asChild`). */
    loading?: boolean;
    /** Size variant. Default: medium. */
    size?: ButtonSize;
    /** Trailing icon — pass `<Icon glyph={<YourIcon />} />`. Button provides the correct size via context; no `size` prop needed on the Icon. */
    trailingIcon?: ReactNode;
    /**
     * When true, disables the control. On a native `<button>`, sets the `disabled`
     * attribute. With `asChild`, sets `aria-disabled`, applies disabled styles, and
     * blocks click / middle-click navigation (the link stays focusable).
     */
    disabled?: boolean;
}
export interface ButtonProps extends ButtonOwnProps, ButtonHTMLAttributes<HTMLButtonElement> {
    /**
     * When true, merges Button props onto the single child element instead of
     * rendering a `<button>`. Use with `<a>` or a router `Link`. Default: false.
     */
    asChild?: false;
    /** Button label. */
    children: ReactNode;
}
export interface ButtonAsChildProps extends ButtonOwnProps, Omit<HTMLAttributes<HTMLElement>, 'children' | 'color'> {
    /**
     * Merges Button props onto the single child element instead of rendering a
     * `<button>`. The child's own props (`href`, `to`, `target`, …) stay on the
     * child. Do not pass `type` — it is not forwarded.
     */
    asChild: true;
    /** Single element to render as the Button (e.g. `<a>` or `<Link>`). Its children become the label. */
    children: ReactElement;
}
type ButtonComponent = {
    (props: ButtonAsChildProps & RefAttributes<HTMLElement>): ReactElement | null;
    (props: ButtonProps & RefAttributes<HTMLButtonElement>): ReactElement | null;
    displayName?: string;
};
/**
 * Buttons let people take actions or make decisions with a single tap or click — saving a
 * form, sending a message, confirming a dialog. Compass ships several button variants, each
 * with the same anatomy and rhythm so they feel like members of the same family.
 *
 * Pass `asChild` with a single `<a>` or router `Link` child to render a navigational CTA
 * with Button styling and anatomy (no nested `<button>`).
 */
declare const Button: ButtonComponent;
export default Button;
//# sourceMappingURL=Button.d.ts.map