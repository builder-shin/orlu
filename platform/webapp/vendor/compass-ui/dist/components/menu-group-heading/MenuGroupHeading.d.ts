import { HTMLAttributes, ReactNode } from 'react';
export interface MenuGroupHeadingProps extends HTMLAttributes<HTMLDivElement> {
    /** The section label text. Rendered in all-caps. Accepts translated nodes (e.g. `<FormattedMessage/>`). */
    label: ReactNode;
}
/**
 * Menu Group Heading is an optional all-caps label that titles a grouped
 * section of Menu Items inside a dropdown or context menu.
 */
export default function MenuGroupHeading({ label, className, ...rest }: MenuGroupHeadingProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=MenuGroupHeading.d.ts.map