import { ChangeEvent, HTMLAttributes, ReactNode } from 'react';
import { AdminPanelExpandedState } from '../admin-panel-header/AdminPanelHeader';
export type { AdminPanelExpandedState };
export interface AdminPanelProps extends Omit<HTMLAttributes<HTMLElement>, 'title' | 'children'> {
    title: ReactNode;
    subtitle?: ReactNode;
    children?: ReactNode;
    className?: string;
    headerActions?: ReactNode;
    iconLeft?: boolean;
    /** Icon forwarded to `AdminPanelHeader`'s 44×44 circular pill. Pass `<Icon glyph={<SomeIcon />} size="20" />`. */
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
    expandedState?: AdminPanelExpandedState;
    defaultExpandedState?: AdminPanelExpandedState;
    onExpandedStateChange?: (state: AdminPanelExpandedState) => void;
    /** Accessible name for the expand button while collapsed. Default: "Expand section". */
    expandLabel?: string;
    /** Accessible name for the expand button while expanded. Default: "Collapse section". */
    collapseLabel?: string;
}
/**
 * System Console admin settings panel: `AdminPanelHeader` plus a body slot
 * for grouped fields. Expand/collapse state is owned here and passed to the header.
 */
export default function AdminPanel({ title, subtitle, headerActions, children, className, iconLeft, leadingIcon, showBeta, betaLabel, showEnterpriseLabel, enterpriseLabel, showButton, buttonLabel, onButtonClick, showSwitch, switchLabel, switchChecked, defaultSwitchChecked, onSwitchChange, switchDisabled, expandable, expandedState: expandedStateProp, defaultExpandedState, onExpandedStateChange, expandLabel, collapseLabel, ...rest }: AdminPanelProps): import("react/jsx-runtime").JSX.Element;
//# sourceMappingURL=AdminPanel.d.ts.map