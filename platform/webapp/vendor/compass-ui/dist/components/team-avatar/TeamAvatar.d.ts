export type TeamAvatarSize = '24' | '28' | '32' | '40' | '48' | '56' | '64' | '72' | '96' | '120';
export type TeamAvatarState = 'default' | 'active';
export interface TeamAvatarProps {
    alt?: string;
    badge?: number;
    className?: string;
    initials?: string;
    size?: TeamAvatarSize;
    src?: string;
    state?: TeamAvatarState;
}
/**
 * Team Avatars identify a Team in Mattermost. Their rounded-square shape sets them apart
 * from circular User Avatars at a glance — same scanning rhythm, different kind of subject.
 */
export default function TeamAvatar({ alt, badge, className, initials, size, src, state, }: TeamAvatarProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=TeamAvatar.d.ts.map