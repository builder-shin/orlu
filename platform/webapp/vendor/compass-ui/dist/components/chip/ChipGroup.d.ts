import { HTMLAttributes, ReactNode } from 'react';
export declare const ChipGroupContext: import('react').Context<boolean>;
export interface ChipGroupProps extends HTMLAttributes<HTMLDivElement> {
    children: ReactNode;
    /** When true, chips are not a tab stop. */
    disabled?: boolean;
}
/** Roving tabindex + focus for a chip inside a ChipGroup. */
export declare function activateChip(el: HTMLElement): void;
/**
 * Toolbar for a set of Chips. Tab lands on the active chip; Left/Right move
 * between chips; Delete, Backspace, Enter, and Space remove the focused chip.
 * The × is mouse-only.
 */
export default function ChipGroup({ children, className, disabled, onKeyDown, onFocus, ...rest }: ChipGroupProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=ChipGroup.d.ts.map