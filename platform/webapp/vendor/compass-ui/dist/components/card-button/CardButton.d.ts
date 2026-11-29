import { ButtonHTMLAttributes, ReactNode } from 'react';
export interface CardButtonProps extends Omit<ButtonHTMLAttributes<HTMLButtonElement>, 'children' | 'title'> {
    /** Leading icon. Pass `<Icon glyph={<SomeIcon />} />` — CardButton provides the correct size (24) via context. */
    icon: ReactNode;
    /** Primary label. */
    title: ReactNode;
    /** Secondary line under the title. */
    description?: ReactNode;
    /** Selected / checked appearance with trailing check. Default: false. */
    selected?: boolean;
    className?: string;
}
/**
 * Card Buttons present a mutually exclusive (or single) choice as a compact
 * card: leading icon, title, optional description, and a check when selected.
 * Pair with `CardButtonGroup` for side-by-side radiogroups (visibility,
 * access mode, etc.).
 */
declare const CardButton: import('react').ForwardRefExoticComponent<CardButtonProps & import('react').RefAttributes<HTMLButtonElement>>;
export default CardButton;
//# sourceMappingURL=CardButton.d.ts.map