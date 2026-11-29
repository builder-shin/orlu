import { InputHTMLAttributes, ReactNode } from 'react';
import { BuiltInButtonProps } from '../../utils/props';
export type SearchInputSize = 'small' | 'medium' | 'large';
export interface SearchInputProps extends Omit<InputHTMLAttributes<HTMLInputElement>, 'size' | 'type'> {
    /** Optional CSS class name. */
    className?: string;
    /** When true, shows invalid/error styling. */
    invalid?: boolean;
    /** Floating label (placeholder-style). Floats above border when filled. */
    label?: ReactNode;
    /** Size variant. Default: Medium. */
    size?: SearchInputSize;
    /** Called when the clear button is pressed. Omit to use built-in clearing. */
    onClear?: () => void;
    /** Accessible name for the clear button. Default: "Clear search". */
    clearLabel?: string;
    /** Extra attributes for the clear button (e.g. `data-testid`). */
    clearButtonProps?: BuiltInButtonProps;
}
/**
 * Search Inputs are the entry point to filtering or finding content — global search, channel
 * switcher, member picker, file finder. They look like a text input with a leading magnifier
 * so the affordance is obvious before the user reads a single word.
 */
declare const SearchInput: import('react').ForwardRefExoticComponent<SearchInputProps & import('react').RefAttributes<HTMLInputElement>>;
export default SearchInput;
//# sourceMappingURL=SearchInput.d.ts.map