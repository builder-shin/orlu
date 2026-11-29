import { ReactNode } from 'react';
type MessageHeaderProps = {
    username: ReactNode;
    timestamp: ReactNode;
    isBot?: boolean;
    /** Default: "Bot". Accepts translated nodes. */
    botLabel?: ReactNode;
};
/**
 * The Message Header sits above every message body — username, optional bot or guest tag,
 * and timestamp. It's the byline of the conversation, so the rules are tight: same parts,
 * same order, every time.
 */
export default function MessageHeader({ username, timestamp, isBot, botLabel, }: MessageHeaderProps): import("react/jsx-runtime").JSX.Element;
export {};
//# sourceMappingURL=MessageHeader.d.ts.map