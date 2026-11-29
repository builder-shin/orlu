export type PaginationDotsOrientation = 'horizontal' | 'vertical';
export type PaginationDotsStyle = 'default' | 'inverted' | 'on-primary';
export interface PaginationDotsProps {
    /** Total number of pages/steps. */
    pages: number;
    /** Currently active page (1-indexed). */
    activePage: number;
    /** Layout orientation. Default: Horizontal. */
    orientation?: PaginationDotsOrientation;
    /** Color style. Default: Default. */
    dotStyle?: PaginationDotsStyle;
    /** Called when a dot is clicked. Receives the 1-indexed page number. */
    onPageChange?: (page: number) => void;
    /** Optional CSS class name. */
    className?: string;
    /** Accessible name for the dot list. Default: "Pages". */
    label?: string;
    /** Accessible name for each dot. Default: `Page {page}`. */
    formatPageLabel?: (page: number) => string;
}
/**
 * Pagination Dots indicate progress through a fixed sequence of steps — most often a
 * multi-step onboarding flow or a swipeable carousel. One dot per step, the active one
 * filled, the rest quiet.
 */
export default function PaginationDots({ pages, activePage, orientation, dotStyle, onPageChange, className, label, formatPageLabel, }: PaginationDotsProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=PaginationDots.d.ts.map