import { ButtonHTMLAttributes, HTMLAttributes, ReactElement, ReactNode, RefAttributes } from 'react';
interface ActionButtonOwnProps {
    /** Pass `<Icon glyph={<SomeIcon />} />` — ActionButton provides the correct size (20) via context. */
    icon: ReactNode;
    /** Visible label. Accepts translated nodes (e.g. `<FormattedMessage/>`). */
    label: ReactNode;
    destructive?: boolean;
    className?: string;
    /**
     * When true, disables the control. On a native `<button>`, sets the `disabled`
     * attribute. With `asChild`, sets `aria-disabled`, applies disabled styles, and
     * blocks click / middle-click navigation (the link stays focusable).
     */
    disabled?: boolean;
}
export interface ActionButtonProps extends ActionButtonOwnProps, ButtonHTMLAttributes<HTMLButtonElement> {
    /**
     * When true, merges ActionButton props onto the single child element instead of
     * rendering a `<button>`. Use with `<a>` or a router `Link`. Default: false.
     */
    asChild?: false;
    /**
     * When set, this is a toggle; maps to `aria-pressed`. Only applies to the native
     * `<button>`; not available with `asChild`.
     */
    active?: boolean;
}
export interface ActionButtonAsChildProps extends ActionButtonOwnProps, Omit<HTMLAttributes<HTMLElement>, 'children' | 'color'> {
    /**
     * Merges ActionButton props onto the single child element instead of rendering a
     * `<button>`. The child's own props (`href`, `to`, `target`, …) stay on the
     * child. Do not pass `type` or `active` — they are not available on links.
     * Pass an empty child; ActionButton supplies the icon and label anatomy.
     */
    asChild: true;
    /** Single empty element to render as the ActionButton (e.g. `<a href="…" />`). */
    children: ReactElement;
}
type ActionButtonComponent = {
    (props: ActionButtonAsChildProps & RefAttributes<HTMLElement>): ReactElement | null;
    (props: ActionButtonProps & RefAttributes<HTMLButtonElement>): ReactElement | null;
    displayName?: string;
};
/**
 * Action Buttons surface a small set of high-frequency actions in a fixed context — a
 * profile popover, a channel info panel, a card. They sit close to the content they act on
 * and read as a row of equal-weight choices.
 *
 * Pass `asChild` with a single empty `<a>` or router `Link` child to render a navigational
 * action with Action Button styling (no nested `<button>`).
 */
declare const ActionButton: ActionButtonComponent;
export default ActionButton;
//# sourceMappingURL=ActionButton.d.ts.map