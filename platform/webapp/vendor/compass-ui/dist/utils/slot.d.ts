import { ReactElement, ReactNode, Ref, RefCallback } from 'react';
type PossibleRef<T> = Ref<T> | undefined;
/** Composes multiple refs into a single callback ref. */
export declare function composeRefs<T>(...refs: Array<PossibleRef<T>>): RefCallback<T>;
/**
 * Reads the ref from a React element across React 18 (`element.ref`) and
 * React 19 (`element.props.ref`).
 */
export declare function getElementRef(element: ReactElement): Ref<unknown> | undefined;
type AnyProps = Record<string, unknown>;
/**
 * Merges Slot (asChild host) props with the child's props.
 * Child props win by default; event handlers are composed (child first;
 * host skipped when the child called `preventDefault()`); `className` and
 * `style` are merged.
 */
export declare function mergeSlotProps(slotProps: AnyProps, childProps: AnyProps): AnyProps;
export interface RenderAsChildOptions {
    /** Single React element to clone (e.g. `<a>` or `<Link>`). */
    child: ReactNode;
    /** Props owned by the host component (className, handlers, aria-*, …). */
    props: AnyProps;
    /** Forwarded ref from the host. */
    ref?: Ref<unknown>;
    /** Anatomy nodes that replace the child's children. */
    content: ReactNode;
    /** When true, apply disabled-link semantics. */
    disabled?: boolean;
    /** BEM disabled class (e.g. `button--disabled`). */
    disabledClassName?: string;
    /**
     * When true, warn in development if the child already has children (they
     * will be replaced). Use for hosts that own their full anatomy
     * (IconButton, ActionButton). Leave false when the host wraps the child's
     * text (Button label).
     */
    warnOnChildContent?: boolean;
}
/**
 * Clones a single child element with merged host props, composed refs, and
 * replacement content. Never forwards `type`. When `disabled`, sets
 * `aria-disabled`, the disabled class, and blocks click / auxclick navigation.
 */
export declare function renderAsChild({ child, props, ref, content, disabled, disabledClassName, warnOnChildContent, }: RenderAsChildOptions): ReactElement | null;
export {};
//# sourceMappingURL=slot.d.ts.map