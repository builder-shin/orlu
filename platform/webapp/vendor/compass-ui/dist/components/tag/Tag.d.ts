import { HTMLAttributes, ReactNode } from 'react';
export type TagType = 'default' | 'info' | 'info-dim' | 'danger' | 'success' | 'warning';
export type TagSize = 'small' | 'x-small';
export type TagCasing = 'title-case' | 'all-caps';
export type TagProps = Omit<HTMLAttributes<HTMLSpanElement>, 'type'> & {
    /** Tag label. Accepts translated nodes (e.g. `<FormattedMessage/>`). */
    label: ReactNode;
    /** Semantic colour type. Default: Default. */
    type?: TagType;
    /** Size variant. Default: X-Small. */
    size?: TagSize;
    /** Text casing. Default: Title Case. */
    casing?: TagCasing;
    /** Leading icon — pass `<Icon glyph={<SomeIcon />} />`; Tag provides the correct size via context (`"10"` for x-small, `"12"` for small). */
    leadingIcon?: ReactNode;
    /** Merged onto the root after variant classes (e.g. layout overrides in a parent row). */
    className?: string;
};
/**
 * Tags are compact pills that mark something — a role (_BOT_, _GUEST_), a tier
 * (_PROFESSIONAL_), a status (_NEW_, _BETA_), or a category. They're scannable signal: a way
 * to surface a small piece of metadata without spending a sentence on it.
 */
export default function Tag({ label, type, size, casing, leadingIcon, className, ...rest }: TagProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=Tag.d.ts.map