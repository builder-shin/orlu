import { HTMLAttributes, ReactNode } from 'react';
import { BuiltInButtonProps } from '../../utils/props';
export type TourPointPointerPosition = 'top-center' | 'top-left' | 'top-right' | 'bottom-center' | 'bottom-left' | 'bottom-right' | 'left-center' | 'right-center';
export interface TourPointProgress {
    pages: number;
    activePage: number;
    onPageChange?: (page: number) => void;
    /** Accessible name for the step dots. Default: "Pages". */
    label?: string;
    /** Accessible name for each step dot. Default: `Page {page}`. */
    formatPageLabel?: (page: number) => string;
}
export interface TourPointPrimaryAction {
    /** Button label. Accepts translated nodes (e.g. `<FormattedMessage/>`). */
    label: ReactNode;
    onClick?: () => void;
    disabled?: boolean;
    /** Shows a spinner in the button and disables it. */
    loading?: boolean;
}
export interface TourPointProps extends Omit<HTMLAttributes<HTMLDivElement>, 'title' | 'children'> {
    /** Tour step heading. Accepts translated nodes (e.g. `<FormattedMessage/>`). */
    title: ReactNode;
    children: ReactNode;
    /** Optional image between body copy and footer (e.g. screenshot as an img). */
    media?: ReactNode;
    /** Where the pointer sits on the card edge; omit or `none` to hide the pointer. */
    pointerPosition?: TourPointPointerPosition | 'none';
    /**
     * Animated marker at the arrow tip (Figma Pulsing Dot). Only applies when a
     * pointer is shown. Default on; set false for reduced motion preference at the
     * callsite or a static tour step.
     */
    showPulsingDot?: boolean;
    onClose?: () => void;
    /** Accessible name for the close button. Default: "Close". */
    closeLabel?: string;
    /** Extra attributes for the close button (e.g. `data-testid`). */
    closeButtonProps?: BuiltInButtonProps;
    progress?: TourPointProgress;
    primaryAction?: TourPointPrimaryAction;
    className?: string;
}
export default function TourPoint({ title, children, media, pointerPosition, showPulsingDot, onClose, closeLabel, closeButtonProps, progress, primaryAction, className, ...rest }: TourPointProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=TourPoint.d.ts.map