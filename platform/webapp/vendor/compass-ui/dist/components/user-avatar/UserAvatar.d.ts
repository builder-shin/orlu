import { ImgHTMLAttributes } from 'react';
/** Figma User Avatar sizes. */
export type UserAvatarSize = '12' | '16' | '20' | '24' | '28' | '32' | '40' | '48' | '56' | '64' | '72' | '80' | '96' | '120';
/** Figma User Avatar Fallback colour variants. */
export type UserAvatarFallbackColor = 'red' | 'purple' | 'neutral' | 'blue' | 'cyan' | 'yellow' | 'green' | 'orange';
export interface UserAvatarProps extends Omit<ImgHTMLAttributes<HTMLImageElement>, 'src' | 'alt' | 'width' | 'height'> {
    /** Alt text for the avatar image. */
    alt: string;
    /** Optional CSS class name. */
    className?: string;
    /**
     * Image URL for the avatar. When omitted, the avatar renders as Fallback
     * (initials on a deterministic colour background).
     */
    src?: string;
    /**
     * Display name used to derive initials and the fallback colour. Defaults
     * to `alt` when not provided.
     */
    name?: string;
    /** Force a specific fallback colour. Hashed from `name`/`alt` if omitted. */
    fallbackColor?: UserAvatarFallbackColor;
    /** Size variant. Figma: Size. Default: 48. */
    size?: UserAvatarSize;
    /** When true, shows online status badge (green dot with check). Figma: Status = On. */
    status?: boolean;
}
/**
 * User Avatars represent a person — usually their uploaded photo, with initials on a colour
 * background as a fallback. Their circular shape distinguishes them from rounded-square Team
 * Avatars at a glance.
 */
export default function UserAvatar({ alt, className, src, name, fallbackColor, size, status, ...imgProps }: UserAvatarProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=UserAvatar.d.ts.map