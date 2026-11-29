import { default as React, ReactNode } from 'react';
export type IconSize = '10' | '12' | '16' | '20' | '24' | '28' | '32' | '40' | '52' | '64' | '104';
/**
 * Maps container size → SVG render size. Icons bleed slightly past the container
 * to strip the built-in clear-space padding from compass-icons SVGs.
 * Pass SVG_SIZE_MAP[size] as the `size` prop on any compass-icons component
 * used as a glyph (e.g. <GlobeIcon size={SVG_SIZE_MAP['24']} />).
 */
export declare const SVG_SIZE_MAP: Record<IconSize, number>;
/**
 * Context published by components that host an icon slot (Button, IconButton,
 * MenuItem, etc.). Icon reads this as a fallback when no `size` prop is passed,
 * so consumers can pass `<Icon glyph={<X />} />` without specifying a size.
 */
export declare const IconSlotContext: React.Context<{
    size: IconSize;
} | null>;
export declare const useIconSlotContext: () => {
    size: IconSize;
} | null;
export interface IconProps {
    /** Optional CSS class name applied to the container. */
    className?: string;
    /**
     * Icon SVG from @orlu/compass-icons (e.g. `<GlobeIcon />`).
     * Icon automatically injects the correct SVG size — no need to pass a size
     * prop on the glyph element. When omitted, shows emoticon-happy-outline.
     */
    glyph?: ReactNode | null;
    /** Container size from the Mattermost icon scale. Default 24. */
    size?: IconSize;
}
/**
 * Icon is the standard wrapper for any glyph from `@orlu/compass-icons`. It enforces a
 * consistent container size, strips the package's built-in clear-space padding, and keeps
 * icons aligned with text and other icons across the system.
 */
export default function Icon({ className, glyph, size, }: IconProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=Icon.d.ts.map