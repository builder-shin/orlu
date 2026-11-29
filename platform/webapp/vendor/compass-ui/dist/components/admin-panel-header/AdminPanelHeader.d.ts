import { ChangeEvent, ReactNode } from 'react';
/** System Console admin panel expand/collapse (`expandedState` in Figma). */
export type AdminPanelExpandedState = 'collapsed' | 'expanded';
export interface AdminPanelHeaderProps {
    /** Passed to the title `h2` for `aria-labelledby` on the parent panel. */
    titleId: string;
    title: ReactNode;
    subtitle?: ReactNode;
    /** Trailing accessory actions rendered after Switch / Primary button and before expand. */
    headerActions?: ReactNode;
    iconLeft?: boolean;
    /** Icon for the 44×44 circular pill. Pass `<Icon glyph={<SomeIcon />} />` — AdminPanelHeader provides the correct size via context. */
    leadingIcon?: ReactNode;
    showBeta?: boolean;
    /** Default: "Beta". Accepts translated nodes. */
    betaLabel?: ReactNode;
    showEnterpriseLabel?: boolean;
    /** Default: "Enterprise". Accepts translated nodes. */
    enterpriseLabel?: ReactNode;
    showButton?: boolean;
    /** Default: "Button". Accepts translated nodes. */
    buttonLabel?: ReactNode;
    onButtonClick?: () => void;
    showSwitch?: boolean;
    switchLabel?: ReactNode;
    switchChecked?: boolean;
    defaultSwitchChecked?: boolean;
    onSwitchChange?: (checked: boolean, event: ChangeEvent<HTMLInputElement>) => void;
    switchDisabled?: boolean;
    expandable?: boolean;
    isExpanded?: boolean;
    onToggleExpand?: () => void;
    /** Accessible name for the expand button while collapsed. Default: "Expand section". */
    expandLabel?: string;
    /** Accessible name for the expand button while expanded. Default: "Collapse section". */
    collapseLabel?: string;
    /** Bottom border under the header row (hidden when expandable and collapsed). */
    showDivider?: boolean;
    className?: string;
}
/**
 * Admin Panel Header is the titled rail for a System Console settings section: optional
 * leading icon, title with optional tags, subtitle, and trailing controls. It is composed
 * inside the [`Admin Panel`](/patterns/admin-panel) pattern; it can also be documented on
 * its own when adjusting header anatomy or behaviour.
 */
export default function AdminPanelHeader({ titleId, title, subtitle, headerActions, iconLeft, leadingIcon, showBeta, betaLabel, showEnterpriseLabel, enterpriseLabel, showButton, buttonLabel, onButtonClick, showSwitch, switchLabel, switchChecked, defaultSwitchChecked, onSwitchChange, switchDisabled, expandable, isExpanded, onToggleExpand, expandLabel, collapseLabel, showDivider, className, }: AdminPanelHeaderProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=AdminPanelHeader.d.ts.map