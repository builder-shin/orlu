import { ReactNode } from 'react';
export interface ChannelInfoMsgHeaderTab {
    /** Label text for this tab. Accepts translated nodes. */
    label: ReactNode;
    /** Whether this tab is currently active/selected. */
    active?: boolean;
    /** Click handler. */
    onClick?: () => void;
}
export interface ChannelInfoMsgHeaderProps {
    /**
     * Channel (or section) label — primary API for Mentions / Saved message
     * indicators. Prefer this over `tabs` for a single channel chip.
     */
    channelName?: ReactNode;
    /** Called when the channel label is pressed (`channelName` mode). */
    onChannelClick?: () => void;
    /**
     * Multi-section tabs for channel info panels. Used when `channelName` is
     * omitted.
     */
    tabs?: ChannelInfoMsgHeaderTab[];
    /**
     * Team name after the channel divider. Omit when the workspace has only one
     * team or the team is already clear from context.
     */
    teamName?: ReactNode;
    /** Optional CSS class name. */
    className?: string;
}
/**
 * The Channel Info Message Header names a channel (or section) and, when useful, the team it
 * belongs to. Use it above posts in Mentions and Saved lists, or as section tabs at the top
 * of a channel info panel.
 */
export default function ChannelInfoMsgHeader({ channelName, onChannelClick, tabs, teamName, className, }: ChannelInfoMsgHeaderProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=ChannelInfoMsgHeader.d.ts.map