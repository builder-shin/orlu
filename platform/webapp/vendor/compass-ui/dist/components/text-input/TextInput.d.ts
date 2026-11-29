import { InputHTMLAttributes, ReactNode } from 'react';
export type TextInputSize = 'small' | 'medium' | 'large';
export interface TextInputProps extends Omit<InputHTMLAttributes<HTMLInputElement>, 'size'> {
    /** Optional CSS class name. */
    className?: string;
    /** When true, shows invalid/error styling. */
    invalid?: boolean;
    /** Floating label content. When provided, label floats on focus or when value is non-empty. */
    label?: ReactNode;
    /** Leading icon — pass `<Icon glyph={<SearchIcon />} />`; TextInput provides the correct size via context. */
    leadingIcon?: ReactNode;
    /** Max length for the input; used with showCharacterCount for counter. */
    maxLength?: number;
    /** When true with maxLength, shows "current / max" character count below input. */
    showCharacterCount?: boolean;
    /** Size variant. Figma: Small (32px), Medium (40px), Large (48px). Default: Medium. */
    size?: TextInputSize;
    /** Trailing icon — pass `<Icon glyph={<SomeIcon />} />`; TextInput provides the correct size via context. */
    trailingIcon?: ReactNode;
}
/**
 * Text Inputs let people enter and edit a single line of text — names, emails, search
 * queries, channel titles. They're the workhorse of every form and modal in Mattermost.
 */
declare const TextInput: import('react').ForwardRefExoticComponent<TextInputProps & import('react').RefAttributes<HTMLInputElement>>;
export default TextInput;
//# sourceMappingURL=TextInput.d.ts.map