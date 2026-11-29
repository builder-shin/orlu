import { HTMLAttributes, MouseEvent, ReactNode } from 'react';
export type ChipSize = 'small' | 'medium' | 'large';
/**
 * Removable chips derive their accessible name from string children as
 * `{label}. Press Delete to remove.`; pass `aria-label` to localize it.
 */
export interface ChipProps extends Omit<HTMLAttributes<HTMLDivElement>, 'children'> {
    /** Chip label. */
    children: ReactNode;
    /** Visual size. Default: Medium. */
    size?: ChipSize;
    /** Reduces vertical and horizontal padding. */
    compact?: boolean;
    /** Leading icon from @orlu/compass-icons. */
    leadingIcon?: ReactNode;
    /** Leading avatar. Overrides leading-icon when both are provided. */
    leadingAvatar?: {
        src: string;
        alt: string;
    };
    /** When provided, shows the remove (×) control and calls this on click. */
    onRemove?: (e: MouseEvent<HTMLButtonElement>) => void;
    /** Shows an error border. */
    error?: boolean;
    /** Adds a colored background overlay. */
    colored?: boolean;
    className?: string;
}
/**
 * Chips are compact, self-contained tokens that represent a selection — a person added to an
 * invite, a filter applied to a search, a chosen value in a tokenizing input. Each Chip
 * stands on its own and is removable or selectable, depending on context.
 */
export default function Chip({ children, size, compact, leadingIcon, leadingAvatar, onRemove, error, colored, className, ...rest }: ChipProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=Chip.d.ts.map