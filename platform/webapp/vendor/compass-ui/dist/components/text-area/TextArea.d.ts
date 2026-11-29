import { TextareaHTMLAttributes, ReactNode } from 'react';
export type TextAreaSize = 'small' | 'medium' | 'large';
export interface TextAreaProps extends Omit<TextareaHTMLAttributes<HTMLTextAreaElement>, 'size'> {
    /** Optional CSS class name. */
    className?: string;
    /** When true, shows invalid/error styling. */
    invalid?: boolean;
    /** Floating label content. When provided, label floats on focus or when value is non-empty. */
    label?: ReactNode;
    /** Max length for the textarea; used with showCharacterCount for counter. */
    maxLength?: number;
    /** When true with maxLength, shows "current / max" character count below textarea. */
    showCharacterCount?: boolean;
    /** Size variant. Default: Medium. */
    size?: TextAreaSize;
}
/**
 * Text Areas let people write long-form text that spans multiple lines — descriptions,
 * channel purposes, message drafts, admin notes. They share their visual rhythm with Text
 * Input but trade the single-line constraint for room to breathe.
 */
declare const TextArea: import('react').ForwardRefExoticComponent<TextAreaProps & import('react').RefAttributes<HTMLTextAreaElement>>;
export default TextArea;
//# sourceMappingURL=TextArea.d.ts.map