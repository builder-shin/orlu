import { ReactNode } from 'react';
import { BuiltInButtonProps } from '../../utils/props';
export type ModalSubtitlePlacement = 'below' | 'beside';
export interface ModalHeaderProps {
    className?: string;
    /** Heading text. Omit (with `hideTitle`) for close-only headers. */
    title?: ReactNode;
    /** Optional secondary text — placement controlled by `subtitlePlacement`. */
    subtitle?: ReactNode;
    /**
     * Where the subtitle sits relative to the title.
     * Figma: Subtitle = Below | Beside. Default: `below`.
     */
    subtitlePlacement?: ModalSubtitlePlacement;
    /** When true, title is visually hidden (close-only chrome; keep `title`/`titleId` for a11y). */
    hideTitle?: boolean;
    /** id for the title element — pair with dialog `aria-labelledby`. */
    titleId?: string;
    /** Back arrow before the title. */
    showBackButton?: boolean;
    onBack?: () => void;
    /** Accessible name for the back button. Default: "Go back". */
    backLabel?: string;
    /** Extra attributes for the back button (e.g. `data-testid`). */
    backButtonProps?: BuiltInButtonProps;
    /** Called when the × is clicked. */
    onClose?: () => void;
    /** Accessible name for the close button. Default: "Close". */
    closeLabel?: string;
    /** Extra attributes for the close button (e.g. `data-testid`). */
    closeButtonProps?: BuiltInButtonProps;
    /** Show bottom border. Figma: Divider = On. Default: true. */
    divider?: boolean;
    /**
     * Optional control before close (Figma Controls = Button / Small Input / …).
     * Host owns the Button, TextInput, etc.
     */
    headerAction?: ReactNode;
    /**
     * Full-width slot rendered below the title row and above the divider.
     * Accepts any ReactNode — SearchInput, Tabs, a custom toolbar, etc.
     * Padding is provided by the slot container; no extra wrapper is needed.
     */
    headerSlot?: ReactNode;
}
/**
 * Modal Header — title row, optional subtitle (below or beside), optional back,
 * optional header action, and close. Compose into `Modal` or use standalone.
 *
 * @see https://www.figma.com/design/qdm5tKododENqnTvjLovDT/Patterns---Modals?node-id=789-15921
 */
export default function ModalHeader({ className, title, subtitle, subtitlePlacement, hideTitle, titleId, showBackButton, onBack, backLabel, backButtonProps, onClose, closeLabel, closeButtonProps, divider, headerAction, headerSlot, }: ModalHeaderProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=ModalHeader.d.ts.map