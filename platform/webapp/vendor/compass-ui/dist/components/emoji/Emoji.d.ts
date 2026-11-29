export type EmojiSize = '10' | '12' | '16' | '20' | '24' | '28' | '32' | '40' | '52' | '64' | '104';
export interface EmojiProps {
    /** Optional CSS class name. */
    className?: string;
    /** Emoji character(s) to display (e.g. "👍", "🎉"). */
    emoji: string;
    /** Size from the Mattermost icon scale. Default 24. */
    size?: EmojiSize;
}
/**
 * Emoji is a compact, inline visual for conveying emotion, intent, or status — on messages,
 * in reactions, in pickers, or sprinkled through UI copy. The component standardises sizing
 * so native Unicode and custom workspace emoji render at a consistent footprint alongside
 * Icon.
 */
export default function Emoji({ className, emoji, size, }: EmojiProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=Emoji.d.ts.map