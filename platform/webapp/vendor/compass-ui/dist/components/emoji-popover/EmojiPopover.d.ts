import { ComponentType, ReactNode } from 'react';
export interface EmojiCategory {
    id: string;
    /** Group heading and category button name. Kept as `string`: it's the button's `aria-label`. */
    label: string;
    /** Icon component rendered in the category navigation bar. */
    icon: ComponentType;
    emojis: string[];
    /** When false the row does not wrap (e.g. Recently Used). @default true */
    wrap?: boolean;
}
export interface EmojiPopoverProps {
    className?: string;
    /** Emoji categories to display, supplied by the host. */
    categories: EmojiCategory[];
    /** Map of base emoji → shortcode name used for footer display. */
    shortcodes?: Record<string, string>;
    /** Pre-seeds the search field. Useful for static specimen demos. */
    defaultQuery?: string;
    /** Focus the search field on mount. */
    autoFocus?: boolean;
    /** Called with the selected emoji character. */
    onEmojiSelect?: (emoji: string) => void;
    /**
     * Called on every query change. Use this to trigger async custom-emoji
     * searches on the host side; local filtering over `categories` always runs.
     */
    onSearch?: (query: string) => void;
    /** Shows a tertiary button in the footer right. Omit to hide the button. */
    onCustomEmojiClick?: () => void;
    /** Label for the custom emoji button. Accepts translated nodes. @default 'Custom emoji' */
    customEmojiLabel?: ReactNode;
    /** Search field placeholder. @default 'Search emojis' */
    searchPlaceholder?: string;
    /** Accessible name for the search clear button. @default 'Clear search' */
    searchClearLabel?: string;
    /** Heading above search results. @default 'Search Results' */
    searchResultsLabel?: ReactNode;
    /** Empty search title. @default 'No emojis found' */
    emptyTitle?: ReactNode;
    /** Empty search description. @default 'Try a different search term.' */
    emptyDescription?: ReactNode;
    /** Footer hint when no emoji is hovered. @default 'Select an Emoji' */
    previewHintLabel?: ReactNode;
    /** Accessible name for the skin tone button. @default 'Select skin tone' */
    skinToneButtonLabel?: string;
    /** Skin tone picker heading. @default 'Skin tone' */
    skinToneLabel?: ReactNode;
    /** Accessible name per skin tone (0 = default). @default 'Default skin tone' / `Skin tone {index}` */
    formatSkinToneLabel?: (index: number) => string;
    /** Accessible name for closing the skin tone picker. @default 'Close skin tone picker' */
    closeSkinTonePickerLabel?: string;
}
export default function EmojiPopover({ className, categories, shortcodes, defaultQuery, autoFocus, onEmojiSelect, onSearch, onCustomEmojiClick, customEmojiLabel, searchPlaceholder, searchClearLabel, searchResultsLabel, emptyTitle, emptyDescription, previewHintLabel, skinToneButtonLabel, skinToneLabel, formatSkinToneLabel, closeSkinTonePickerLabel, }: EmojiPopoverProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=EmojiPopover.d.ts.map