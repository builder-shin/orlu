import { HTMLAttributes, ReactNode } from 'react';
import { BuiltInButtonProps } from '../../utils/props';
export type TabsAppearance = 'default' | 'underlined';
export interface TabItem {
    /** Unique key for this tab. */
    key: string;
    /** Tab label. Accepts translated nodes (e.g. `<FormattedMessage/>`). */
    label: ReactNode;
    /** Optional count badge number. */
    countBadge?: number;
    /** When true, shows an unread dot badge. */
    unreadBadge?: boolean;
    /** Optional id for this tab (pair with `panelId` for `aria-controls`). */
    id?: string;
    /** Optional id of the host tabpanel this tab controls. */
    panelId?: string;
    /** When true, the tab can't be selected and arrow-key navigation skips it. */
    disabled?: boolean;
    /** Native tooltip text, e.g. to explain why the tab is disabled. */
    title?: string;
    /**
     * Extra attributes for this tab's `<button>` (e.g. `data-testid`). Tab
     * semantics (`role`, `aria-selected`, `tabIndex`, handlers) take precedence.
     */
    buttonProps?: BuiltInButtonProps;
}
export interface TabsProps extends Omit<HTMLAttributes<HTMLDivElement>, 'onChange'> {
    /** Array of tab items to display. */
    tabs: TabItem[];
    /** Key of the currently active tab. */
    activeKey: string;
    /** Called when a tab is selected. */
    onChange: (key: string) => void;
    /** Optional CSS class name. */
    className?: string;
    /** Optional trailing controls rendered to the right of the tabs. */
    controls?: ReactNode;
    /** Visual style. `underlined` shows a bottom rule with an indicator under the active tab. Default: `default`. */
    appearance?: TabsAppearance;
    /** Visually hidden text announced with a tab's unread dot. Default: "Unread". */
    unreadLabel?: ReactNode;
}
/**
 * Tabs let people switch between sibling views inside the same surface — Mentions in the
 * right sidebar, sections of a settings panel, or filters on a list. The content area
 * changes; the surrounding chrome doesn't.
 */
export default function Tabs({ tabs, activeKey, onChange, className, controls, unreadLabel, appearance, ...rest }: TabsProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=Tabs.d.ts.map