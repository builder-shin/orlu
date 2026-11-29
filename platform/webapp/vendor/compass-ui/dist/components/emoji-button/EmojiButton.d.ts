import { ButtonHTMLAttributes } from 'react';
import { EmojiSize } from '../emoji/Emoji';
export type EmojiButtonSize = 'x-small' | 'small' | 'medium' | 'large';
/** Emoji size (px string) per EmojiButton size. Use when you need to override the emoji independently. */
export declare const EMOJI_BUTTON_EMOJI_SIZES: Record<EmojiButtonSize, EmojiSize>;
export type EmojiButtonPadding = 'default' | 'compact';
export interface EmojiButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    /** Optional CSS class name. */
    className?: string;
    /** Emoji character(s) to display (e.g. "👍", "🎉"). */
    emoji: string;
    /** Size variant. Default: small. */
    size?: EmojiButtonSize;
    /** Reduces padding within each size tier, matching IconButton compact. Default: default. */
    padding?: EmojiButtonPadding;
    /** When true, forces the subtler pressed/active visual. */
    active?: boolean;
    /** When true, shows toggled/selected state. */
    toggled?: boolean;
}
/**
 * EmojiButton is a compact, label-free button that renders an emoji as its visual — the
 * emoji-picker counterpart to IconButton. Use it for emoji selection grids, skin-tone
 * selectors, and any surface where an emoji character is the primary affordance.
 *
 * Every EmojiButton must pair with an `aria-label` that names the action or the emoji it
 * represents.
 */
export default function EmojiButton({ className, emoji, size, padding, active, toggled, type, ...rest }: EmojiButtonProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=EmojiButton.d.ts.map